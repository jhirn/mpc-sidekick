// sidekick-panel: an LD_PRELOAD add-in for the MPC app.
//
// The MPC owns the front panel's rawmidi device (/dev/snd/midiC0D0) exclusively, so no
// other process can see or send panel MIDI. This library runs inside the MPC app and wraps
// the libc calls the app uses on that device:
//
//   open*/close   remember which fds are the panel (by path)
//   read/write    see panel traffic: button notes in, LED updates out
//   ppoll/poll    wake the app's MIDI thread when we have bytes to inject
//
// It only wraps libc symbols, never addresses inside the MPC binary, so a firmware update
// can't make it jump into the wrong code. What an update CAN change is the panel's note
// map, so injecting is gated:
//
//   * the firmware build (/etc/version) must be one we tested, or the force flag file exists;
//   * the panel input fd must have been found;
//   * the disable flag file must not exist.
//
// When the gate is closed the add-in only observes. Everything it learns goes to
// /dev/shm/mpc-sidekick/panel.json, which the relay reads; the controller script and its
// Q-Link rendering don't depend on this library at all.
//
// The panel map (Live III, firmware 20261106132031):
//   in   note 0x00 ch1   Q-Link button (press cycles banks 1-4; with Shift, backwards)
//   in   note 0x31 ch1   Shift
//   out  CC 0x5a-0x5d    bank 1-4 LEDs: non-zero = the active bank
// Bank selection also needs a runtime check: it stays off until a bank LED write has been
// seen, so a firmware that moved the LEDs (and likely the button) never gets injected into.
//
// Commands: /dev/shm/mpc-sidekick/panel-cmd, "<seq> <command>" per line, newest last,
// replaced by rename. Lines with a seq at or below the last one run are skipped.
//   qlink next | qlink prev | qlink bank <1-4>
//   raw <hex bytes>    inject into the panel input (development)
//   trace 1|0          log panel traffic to /dev/shm/mpc-sidekick/panel.trace
//
// No headers but the compiler's own: it is cross-compiled without a Linux sysroot, like
// bridge/bridge.c. Constants and layouts below are Linux aarch64 (asm-generic).

#include <stdarg.h>

typedef unsigned char u8;
typedef unsigned long usize;
typedef long ssize;
typedef unsigned long nfds_t;

struct pollfd {
	int fd;
	short events, revents;
};
struct timespec {
	long sec, nsec;
};

#define POLLIN 0x1
#define O_WRONLY 01
#define O_RDWR 02
#define O_CREAT 0100
#define O_TRUNC 01000
#define O_APPEND 02000
#define O_NONBLOCK 04000
#define O_CLOEXEC 02000000
#define AT_FDCWD (-100)
#define EFD_NONBLOCK 04000
#define EFD_CLOEXEC 02000000
#define IN_CLOSE_WRITE 0x8
#define IN_MOVED_TO 0x80
#define IN_NONBLOCK 04000
#define IN_CLOEXEC 02000000
#define CLOCK_MONOTONIC 1
#define RTLD_NEXT ((void *)-1l)

extern void *dlsym(void *, const char *);
extern int *__errno_location(void);
extern int eventfd(unsigned, int);
extern int inotify_init1(int);
extern int inotify_add_watch(int, const char *, unsigned);
extern int mkdir(const char *, unsigned);
extern int rename(const char *, const char *);
extern int access(const char *, int);
extern int clock_gettime(int, struct timespec *);
extern int snprintf(char *, usize, const char *, ...);
extern int pthread_create(void *, const void *, void *(*)(void *), void *);
extern int pthread_detach(unsigned long);

#define DIR "/dev/shm/mpc-sidekick"
#define CMD_FILE DIR "/panel-cmd"
#define STATUS_FILE DIR "/panel.json"
#define TRACE_FILE DIR "/panel.trace"
#define FLAG_DIR "/data/mpc-sidekick"
#define FORCE_FLAG FLAG_DIR "/panel-force"   // inject even on an untested firmware
#define OFF_FLAG FLAG_DIR "/panel-off"       // never inject
#define TRACE_FLAG FLAG_DIR "/panel-trace"   // trace from startup
#define TRACE_MAX (4 << 20)

// Firmware builds (/etc/version) the panel note map was checked on.
static const char *const TESTED[] = {"20261106132031"};

#define VERSION "0.2.0"

// ------------------------------------------------------------- real calls ---

typedef int (*open_fn)(const char *, int, ...);
typedef int (*openat_fn)(int, const char *, int, ...);
typedef int (*close_fn)(int);
typedef ssize (*rw_fn)(int, void *, usize);
typedef ssize (*w_fn)(int, const void *, usize);
typedef int (*ppoll_fn)(struct pollfd *, nfds_t, const struct timespec *, const void *);
typedef int (*poll_fn)(struct pollfd *, nfds_t, int);

static open_fn r_open, r_open64;
static openat_fn r_openat, r_openat64;
static close_fn r_close;
static rw_fn r_read;
static w_fn r_write;
static ppoll_fn r_ppoll;
static poll_fn r_poll;

static void resolve(void) {
	if (__atomic_load_n(&r_read, __ATOMIC_ACQUIRE)) return;
	r_open = (open_fn)dlsym(RTLD_NEXT, "open");
	r_open64 = (open_fn)dlsym(RTLD_NEXT, "open64");
	r_openat = (openat_fn)dlsym(RTLD_NEXT, "openat");
	r_openat64 = (openat_fn)dlsym(RTLD_NEXT, "openat64");
	r_close = (close_fn)dlsym(RTLD_NEXT, "close");
	r_write = (w_fn)dlsym(RTLD_NEXT, "write");
	r_ppoll = (ppoll_fn)dlsym(RTLD_NEXT, "ppoll");
	r_poll = (poll_fn)dlsym(RTLD_NEXT, "poll");
	if (!r_open64) r_open64 = r_open;
	if (!r_openat64) r_openat64 = r_openat;
	__atomic_store_n(&r_read, (rw_fn)dlsym(RTLD_NEXT, "read"), __ATOMIC_RELEASE);
}

// ------------------------------------------------------------------ utils ---

static int prefix(const char *s, const char *p) {
	while (*p)
		if (*s++ != *p++) return 0;
	return 1;
}
static int same(const char *a, const char *b) {
	while (*a && *a == *b) a++, b++;
	return *a == *b;
}
static long now_ms(void) {
	struct timespec t;
	clock_gettime(CLOCK_MONOTONIC, &t);
	return t.sec * 1000 + t.nsec / 1000000;
}
static void say(const char *msg) { // to the acvs journal
	char b[256];
	int n = snprintf(b, sizeof b, "MpcSidekick-panel: %s\n", msg);
	if (n > 0) r_write(2, b, (usize)n < sizeof b ? (usize)n : sizeof b - 1);
}

// --------------------------------------------------------------- fd roles ---

#define MAXFD 4096
enum { ROLE_NONE, ROLE_IN, ROLE_OUT, ROLE_INOUT };
static u8 role[MAXFD];
static int panel_in = -1; // the fd the app reads the panel from

static int role_of(int fd) { return fd >= 0 && fd < MAXFD ? role[fd] : ROLE_NONE; }

// ------------------------------------------------------------------ state ---

static struct {
	long reads, writes, injected, delivered, polls_hooked;
	int tested, forced, off, inject_ok;
	int bank; // 1-4 from the bank LEDs, 0 until one is seen
	char fw[32];
} st;

static int trace_fd = -1;
static long trace_size;
static int trace_on;

static void trace(char dir, int fd, const u8 *b, ssize n) {
	if (!trace_on || trace_fd < 0 || n <= 0 || trace_size > TRACE_MAX) return;
	char line[1024];
	int o = snprintf(line, sizeof line, "%ld %c%d", now_ms(), dir, fd);
	for (ssize i = 0; i < n && o < (int)sizeof line - 4; i++) o += snprintf(line + o, sizeof line - o, " %02x", b[i]);
	line[o++] = '\n';
	trace_size += o;
	r_write(trace_fd, line, (usize)o);
}

static void trace_set(int on) {
	if (on && trace_fd < 0) {
		trace_fd = r_open(TRACE_FILE, O_WRONLY | O_CREAT | O_TRUNC | O_APPEND | O_CLOEXEC, 0644);
		trace_size = 0;
	}
	trace_on = on && trace_fd >= 0;
}

// ------------------------------------------------------------ bank detection ---

#define NOTE_QLINK 0x00
#define NOTE_SHIFT 0x31
#define CC_BANK1 0x5a

// Scan what the app sends the panel for bank LED changes. Sysex is skipped; running
// status is followed within one write (the app sends whole messages per write).
static void watch_leds(const u8 *b, ssize n) {
	u8 status = 0;
	for (ssize i = 0; i < n;) {
		u8 c = b[i];
		if (c == 0xf0) {
			while (i < n && b[i] != 0xf7) i++;
			i++;
			continue;
		}
		if (c >= 0xf8) { // realtime, can sit anywhere
			i++;
			continue;
		}
		if (c & 0x80) status = c, i++;
		if (!status) {
			i++;
			continue;
		}
		u8 kind = status & 0xf0;
		int len = kind == 0xc0 || kind == 0xd0 ? 1 : status >= 0xf0 ? 0 : 2;
		if (i + len > n) break;
		if (status == 0xb0 && b[i] >= CC_BANK1 && b[i] < CC_BANK1 + 4 && b[i + 1])
			__atomic_store_n(&st.bank, b[i] - CC_BANK1 + 1, __ATOMIC_RELEASE);
		i += len;
	}
}

// ---------------------------------------------------------- injection queue ---

static u8 q[512];
static unsigned qh, qt; // head (read), tail (write), modulo sizeof q
static int qlock;
static int wake_fd = -1; // eventfd: readable while q has bytes

static void lock(void) {
	while (__atomic_exchange_n(&qlock, 1, __ATOMIC_ACQUIRE))
		;
}
static void unlock(void) { __atomic_store_n(&qlock, 0, __ATOMIC_RELEASE); }
static int q_has(void) { return __atomic_load_n(&qh, __ATOMIC_ACQUIRE) != __atomic_load_n(&qt, __ATOMIC_ACQUIRE); }

static int inject(const u8 *b, int n) {
	if (!st.inject_ok || wake_fd < 0 || n <= 0) return 0;
	lock();
	unsigned used = (qt - qh) % sizeof q;
	if (used + n >= sizeof q) {
		unlock();
		return 0;
	}
	for (int i = 0; i < n; i++) q[(qt + i) % sizeof q] = b[i];
	__atomic_store_n(&qt, (qt + n) % sizeof q, __ATOMIC_RELEASE);
	unsigned long one = 1;
	r_write(wake_fd, &one, 8);
	unlock();
	st.injected += n;
	return 1;
}

// Called instead of the real read when injected bytes are waiting.
static ssize q_read(u8 *buf, usize cap) {
	lock();
	usize n = 0;
	while (qh != qt && n < cap) {
		buf[n++] = q[qh];
		qh = (qh + 1) % sizeof q;
	}
	if (qh == qt) {
		unsigned long v;
		r_read(wake_fd, &v, 8); // nonblocking: reset the eventfd
	}
	unlock();
	st.delivered += n;
	trace('I', panel_in, buf, (ssize)n);
	return (ssize)n;
}

// ------------------------------------------------------------ the wrappers ---

static void start(void);

static void note_open(int fd, const char *path, int flags) {
	if (fd < 0 || fd >= MAXFD || !path || !prefix(path, "/dev/snd/midiC")) return;
	int acc = flags & 3;
	role[fd] = acc == O_WRONLY ? ROLE_OUT : acc == O_RDWR ? ROLE_INOUT : ROLE_IN;
	if (role[fd] != ROLE_OUT && panel_in < 0) panel_in = fd;
	char m[128];
	snprintf(m, sizeof m, "panel fd %d %s (%s)", fd, path, role[fd] == ROLE_OUT ? "out" : "in");
	say(m);
	start();
}

// The mode argument is only passed with O_CREAT or O_TMPFILE (__O_TMPFILE is 020000000).
static int mode_of(int flags, va_list ap) { return flags & (O_CREAT | 020000000) ? va_arg(ap, int) : 0; }

int open(const char *p, int f, ...) {
	resolve();
	va_list ap;
	va_start(ap, f);
	int m = mode_of(f, ap);
	va_end(ap);
	int fd = r_open(p, f, m);
	note_open(fd, p, f);
	return fd;
}
int open64(const char *p, int f, ...) {
	resolve();
	va_list ap;
	va_start(ap, f);
	int m = mode_of(f, ap);
	va_end(ap);
	int fd = r_open64(p, f, m);
	note_open(fd, p, f);
	return fd;
}
int openat(int d, const char *p, int f, ...) {
	resolve();
	va_list ap;
	va_start(ap, f);
	int m = mode_of(f, ap);
	va_end(ap);
	int fd = r_openat(d, p, f, m);
	note_open(fd, p, f);
	return fd;
}
int openat64(int d, const char *p, int f, ...) {
	resolve();
	va_list ap;
	va_start(ap, f);
	int m = mode_of(f, ap);
	va_end(ap);
	int fd = r_openat64(d, p, f, m);
	note_open(fd, p, f);
	return fd;
}
// Fortified callers (_FORTIFY_SOURCE) use these.
int __open_2(const char *p, int f) { return open(p, f); }
int __open64_2(const char *p, int f) { return open64(p, f); }

int close(int fd) {
	resolve();
	if (fd >= 0 && fd < MAXFD && role[fd]) {
		role[fd] = ROLE_NONE;
		if (fd == panel_in) panel_in = -1;
	}
	return r_close(fd);
}

ssize read(int fd, void *buf, usize n) {
	resolve();
	if (fd != panel_in || fd < 0) return r_read(fd, buf, n);
	if (q_has()) return q_read(buf, n);
	ssize r = r_read(fd, buf, n);
	if (r > 0) {
		st.reads++;
		trace('<', fd, buf, r);
	}
	return r;
}

ssize write(int fd, const void *buf, usize n) {
	resolve();
	ssize r = r_write(fd, buf, n);
	if (r > 0 && role_of(fd) != ROLE_NONE && role_of(fd) != ROLE_IN) {
		st.writes++;
		watch_leds(buf, r);
		trace('>', fd, buf, r);
	}
	return r;
}

static int panel_index(struct pollfd *fds, nfds_t n) {
	if (panel_in < 0 || !st.inject_ok) return -1;
	for (nfds_t i = 0; i < n; i++)
		if (fds[i].fd == panel_in && (fds[i].events & POLLIN)) return (int)i;
	return -1;
}

// Poll the caller's fds plus our eventfd. When the eventfd fires, report the panel fd as
// readable, so the app reads it and gets the queued bytes from read() above.
#define MAXPOLL 32
static int hooked_poll(struct pollfd *fds, nfds_t n, int idx, const struct timespec *ts, const void *ss, int ms) {
	st.polls_hooked++;
	for (;;) {
		if (q_has()) {
			for (nfds_t i = 0; i < n; i++) fds[i].revents = 0;
			fds[idx].revents = POLLIN;
			return 1;
		}
		struct pollfd l[MAXPOLL + 1];
		for (nfds_t i = 0; i < n; i++) l[i] = fds[i];
		l[n].fd = wake_fd, l[n].events = POLLIN, l[n].revents = 0;
		int r = ts || ss || ms == -2 ? r_ppoll(l, n + 1, ts, ss) : r_poll(l, n + 1, ms);
		for (nfds_t i = 0; i < n; i++) fds[i].revents = l[i].revents;
		if (r <= 0 || !(l[n].revents & POLLIN)) return r;
		r--; // our eventfd counted
		if (q_has()) {
			if (!fds[idx].revents) r++;
			fds[idx].revents |= POLLIN;
		}
		if (r > 0) return r;
		// The queue drained between the wakeup and now: poll again. A timeout restarts,
		// so this wait can run a little long; the app only uses it to idle.
	}
}

int ppoll(struct pollfd *fds, nfds_t n, const struct timespec *ts, const void *ss) {
	resolve();
	int idx = n <= MAXPOLL ? panel_index(fds, n) : -1;
	if (idx < 0) return r_ppoll(fds, n, ts, ss);
	return hooked_poll(fds, n, idx, ts, ss, -2);
}

int poll(struct pollfd *fds, nfds_t n, int ms) {
	resolve();
	int idx = n <= MAXPOLL ? panel_index(fds, n) : -1;
	if (idx < 0) return r_poll(fds, n, ms);
	return hooked_poll(fds, n, idx, 0, 0, ms < 0 ? -1 : ms);
}

// Fortified callers (_FORTIFY_SOURCE) use these.
int __poll_chk(struct pollfd *fds, nfds_t n, int ms, usize len) {
	(void)len;
	return poll(fds, n, ms);
}
int __ppoll_chk(struct pollfd *fds, nfds_t n, const struct timespec *ts, const void *ss, usize len) {
	(void)len;
	return ppoll(fds, n, ts, ss);
}
ssize __read_chk(int fd, void *buf, usize n, usize len) {
	(void)len;
	return read(fd, buf, n);
}

// ------------------------------------------------------------ the control thread ---

static int read_file(const char *path, char *buf, int cap) {
	int fd = r_open(path, O_CLOEXEC);
	if (fd < 0) return -1;
	int n = 0;
	for (;;) {
		ssize r = r_read(fd, buf + n, cap - 1 - n);
		if (r <= 0) break;
		n += (int)r;
	}
	r_close(fd);
	buf[n] = 0;
	return n;
}

static int can_select(void) { return st.inject_ok && panel_in >= 0 && st.bank; }

static void write_status(void) {
	char b[640], bankstr[8] = "null";
	if (st.bank) snprintf(bankstr, sizeof bankstr, "%d", st.bank);
	int n = snprintf(b, sizeof b,
	                 "{\"version\":\"%s\",\"firmware\":\"%s\",\"tested\":%s,\"forced\":%s,\"off\":%s,"
	                 "\"panel_found\":%s,\"can_inject\":%s,\"trace\":%s,\"reads\":%ld,\"writes\":%ld,"
	                 "\"injected\":%ld,\"delivered\":%ld,\"pending\":%u,\"polls_hooked\":%ld,"
	                 "\"bank\":%s,\"can_select_bank\":%s,\"can_select_mode\":false,\"t\":%ld}\n",
	                 VERSION, st.fw, st.tested ? "true" : "false", st.forced ? "true" : "false",
	                 st.off ? "true" : "false", panel_in >= 0 ? "true" : "false",
	                 st.inject_ok ? "true" : "false", trace_on ? "true" : "false", st.reads, st.writes,
	                 st.injected, st.delivered, (qt - qh) % (unsigned)sizeof q, st.polls_hooked, bankstr,
	                 can_select() ? "true" : "false", now_ms());
	int fd = r_open(STATUS_FILE ".tmp", O_WRONLY | O_CREAT | O_TRUNC | O_CLOEXEC, 0644);
	if (fd < 0) return;
	r_write(fd, b, (usize)n);
	r_close(fd);
	rename(STATUS_FILE ".tmp", STATUS_FILE);
}

static int hexval(char c) {
	return c >= '0' && c <= '9' ? c - '0' : c >= 'a' && c <= 'f' ? c - 'a' + 10 : c >= 'A' && c <= 'F' ? c - 'A' + 10 : -1;
}

static void sleep_ms(int ms) { r_poll(0, 0, ms); }

// Press and release, as two reads like the real button. Then wait for the app to light
// the next bank LED, so a following press isn't lost.
static int press(u8 note, int shifted) {
	int before = st.bank;
	u8 sh_on[] = {0x90, NOTE_SHIFT, 0x7f}, sh_off[] = {0x80, NOTE_SHIFT, 0x00};
	u8 on[] = {0x90, note, 0x7f}, off[] = {0x80, note, 0x00};
	if (shifted && !inject(sh_on, 3)) return 0;
	if (shifted) sleep_ms(20);
	int ok = inject(on, 3);
	sleep_ms(30);
	ok = inject(off, 3) && ok;
	if (shifted) sleep_ms(20), inject(sh_off, 3);
	for (int t = 0; ok && t < 30 && st.bank == before; t++) sleep_ms(10);
	return ok && st.bank != before;
}

static void qlink(const char *arg) {
	char m[96];
	if (!can_select()) {
		say("qlink: bank selection is off (gate closed, or no bank LED seen yet)");
		return;
	}
	int steps = 0; // forward presses; negative = backward
	if (same(arg, "next")) steps = 1;
	else if (same(arg, "prev")) steps = -1;
	else if (prefix(arg, "bank ") && arg[5] >= '1' && arg[5] <= '4' && !arg[6]) {
		steps = (arg[5] - '0' - st.bank + 4) % 4;
		if (steps == 3) steps = -1;
	} else {
		snprintf(m, sizeof m, "qlink: unknown '%s'", arg);
		say(m);
		return;
	}
	for (int i = 0; i < (steps < 0 ? -steps : steps); i++)
		if (!press(NOTE_QLINK, steps < 0)) {
			snprintf(m, sizeof m, "qlink %s: the bank LED didn't move (bank %d)", arg, st.bank);
			say(m);
			break;
		}
}

static void run(const char *c) {
	char m[160];
	if (prefix(c, "qlink ")) {
		qlink(c + 6);
		return;
	}
	if (prefix(c, "raw ")) {
		u8 b[64];
		int n = 0;
		for (const char *p = c + 4; *p && n < (int)sizeof b;) {
			if (*p == ' ') {
				p++;
				continue;
			}
			int hi = hexval(p[0]), lo = hexval(p[1]);
			if (hi < 0 || lo < 0) return;
			b[n++] = (u8)(hi << 4 | lo);
			p += 2;
		}
		snprintf(m, sizeof m, "inject %d bytes: %s", n, inject(b, n) ? "queued" : "refused (gate closed or full)");
		say(m);
	} else if (prefix(c, "trace ")) {
		trace_set(c[6] == '1');
	}
}

static long last_seq = -1;

static void read_cmds(int skip) {
	static char buf[4096];
	if (read_file(CMD_FILE, buf, sizeof buf) < 0) return;
	for (char *line = buf; *line;) {
		char *end = line;
		while (*end && *end != '\n') end++;
		char save = *end;
		*end = 0;
		long seq = 0;
		char *p = line;
		while (*p >= '0' && *p <= '9') seq = seq * 10 + (*p++ - '0');
		if (p > line && *p == ' ' && seq > last_seq) {
			last_seq = seq;
			if (!skip) run(p + 1);
		}
		*end = save;
		line = *end ? end + 1 : end;
	}
}

static void *control(void *arg) {
	(void)arg;
	mkdir(DIR, 0755);
	int in = inotify_init1(IN_NONBLOCK | IN_CLOEXEC);
	if (in >= 0) inotify_add_watch(in, DIR, IN_CLOSE_WRITE | IN_MOVED_TO);
	read_cmds(1); // skip anything queued before this start
	long next_status = 0;
	int shown_bank = -1;
	for (;;) {
		struct pollfd p = {in, POLLIN, 0};
		r_poll(&p, in >= 0 ? 1 : 0, 40);
		if (p.revents & POLLIN) {
			static char ev[4096];
			while (r_read(in, ev, sizeof ev) > 0)
				;
			read_cmds(0);
		}
		if (in < 0) read_cmds(0);
		if (now_ms() >= next_status || st.bank != shown_bank) {
			shown_bank = st.bank;
			write_status();
			next_status = now_ms() + 1000;
		}
	}
	return 0;
}

static int started;

static void start(void) {
	if (__atomic_exchange_n(&started, 1, __ATOMIC_ACQ_REL)) return;
	char b[64];
	if (read_file("/etc/version", b, sizeof b) > 0) {
		int i = 0;
		while (b[i] && b[i] != '\n' && i < (int)sizeof st.fw - 1) st.fw[i] = b[i], i++;
		st.fw[i] = 0;
	}
	for (usize i = 0; i < sizeof TESTED / sizeof *TESTED; i++)
		if (same(st.fw, TESTED[i])) st.tested = 1;
	st.forced = access(FORCE_FLAG, 0) == 0;
	st.off = access(OFF_FLAG, 0) == 0;
	wake_fd = eventfd(0, EFD_NONBLOCK | EFD_CLOEXEC);
	st.inject_ok = !st.off && (st.tested || st.forced) && wake_fd >= 0;
	trace_set(access(TRACE_FLAG, 0) == 0);
	char m[160];
	snprintf(m, sizeof m, "v%s firmware %s %s; inject %s%s", VERSION, st.fw, st.tested ? "(tested)" : "(untested)",
	         st.inject_ok ? "on" : "off", trace_on ? "; tracing" : "");
	say(m);
	unsigned long th;
	if (pthread_create(&th, 0, control, 0) == 0) pthread_detach(th);
}
