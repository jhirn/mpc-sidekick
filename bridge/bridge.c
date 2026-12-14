// File bridge for MpcSidekick.lua, loaded with package.loadlib.
//
// The MPC's Lua has no io or os, and the MPC binary doesn't export the Lua C API.
// So this library only READS its string arguments, using the Lua 5.4 memory layout
// (same in 5.4.7, which the MPC embeds, and the 5.4.x used by the tests). It never
// writes interpreter memory. It answers by returning its last N arguments, and the
// script counts them with select("#", ...).
//
//   sidekick_write(dir, json)      -> 1 value if state.json was replaced, else 0
//   sidekick_skip(dir)             -> 0 values; forgets commands queued so far
//   sidekick_poll(dir, 0, 0, 0)    -> 0 none, 1 new, 2 qset, 3 qtwist
//   sidekick_arg(k, <255 pads>)    -> the last polled command's argument k (1-4, 0-255),
//                                     as that many values
//   sidekick_preloaded()           -> 1 value if this app start has Sidekick's add-in
//                                     (panel.so in LD_PRELOAD), else 0
//
// No headers: it is cross-compiled without a Linux sysroot.

typedef unsigned char u8;
typedef unsigned long size;
typedef long ssize;

extern int creat(const char *, unsigned short);
extern int open(const char *, int, ...);
extern ssize read(int, void *, size);
extern ssize write(int, const void *, size);
extern int close(int);
extern int rename(const char *, const char *);
extern int fork(void);
extern int execv(const char *, char *const []);
extern int waitpid(int, int *, int);
extern void _exit(int);

// Copy memory that may not be what we think it is. On Linux a bad address is an
// error, not a crash of the MPC app.
#ifdef __linux__
struct iov {
	void *base;
	size len;
};
extern int getpid(void);
extern ssize process_vm_readv(int, const struct iov *, size, const struct iov *, size, size);
static int peek(void *dst, const void *src, size n) {
	struct iov l = {dst, n}, r = {(void *)src, n};
	return process_vm_readv(getpid(), &l, 1, &r, 1, 0) == (ssize)n;
}
#else
static int peek(void *dst, const void *src, size n) {
	if (!src) return 0;
	for (size i = 0; i < n; i++) ((u8 *)dst)[i] = ((const u8 *)src)[i];
	return 1;
}
#endif

// Lua 5.4 layouts (lstate.h, lobject.h), only the leading fields.
struct state {
	void *next;
	u8 tt, marked, status, allowhook;
	unsigned short nci;
	u8 *top;
	void *global;
	u8 **ci; // first field of CallInfo is func
};
struct value {
	const u8 *gc;
	u8 tt;
};
struct string {
	void *next;
	u8 tt, marked, extra, shrlen;
	unsigned hash;
	size lnglen;
};
_Static_assert(sizeof(struct value) == 16, "TValue");
_Static_assert(sizeof(struct string) == 24, "TString header");
_Static_assert(__builtin_offsetof(struct state, top) == 16, "lua_State.top");
_Static_assert(__builtin_offsetof(struct state, ci) == 32, "lua_State.ci");

#define LUA_THREAD 8
#define SHORT_STR 0x44 // LUA_VSHRSTR | collectable
#define LONG_STR 0x54  // LUA_VLNGSTR | collectable

// Argument i (1-based), if there are exactly nargs and it is a string.
static const u8 *arg(const void *L, int nargs, int i, size *len) {
	struct state s;
	struct value v;
	struct string str;
	u8 *func;
	if (!peek(&s, L, sizeof s) || s.tt != LUA_THREAD || !peek(&func, s.ci, sizeof func)) return 0;
	if (s.top - func != 16 * (nargs + 1)) return 0;
	if (!peek(&v, func + 16 * i, sizeof v) || (v.tt != SHORT_STR && v.tt != LONG_STR)) return 0;
	if (!peek(&str, v.gc, sizeof str) || (str.tt | 0x40) != v.tt) return 0;
	*len = v.tt == SHORT_STR ? str.shrlen : str.lnglen;
	return v.gc + sizeof str;
}

// out = <dir argument> + name
static int path(const void *L, int nargs, const char *name, char out[256]) {
	size n;
	const u8 *dir = arg(L, nargs, 1, &n);
	if (!dir || n == 0 || n > 200 || !peek(out, dir, n)) return 0;
	do out[n++] = *name;
	while (*name++);
	return 1;
}

int sidekick_write(void *L) {
	char tmp[256], dst[256];
	size len;
	const u8 *json = arg(L, 2, 2, &len);
	if (!json || len == 0 || len > 65536) return 0;
	if (!path(L, 2, "/state.json.tmp", tmp) || !path(L, 2, "/state.json", dst)) return 0;
	int fd = creat(tmp, 0644);
	if (fd < 0) return 0;
	int ok = write(fd, json, len) == (ssize)len;
	close(fd);
	return ok && rename(tmp, dst) == 0;
}

static unsigned long last; // highest command seq seen
#define NARGS 4
static int cmd_args[NARGS]; // the last polled command's numeric arguments, 0-255

// Next command after `last`: its 1-based index in names, 0 for none.
// Lines are "<seq> <action>[ <n>...]", up to NARGS numbers 0-255 after the action.
static int next_command(const void *L, int nargs) {
	// Order must match POLL in MpcSidekick.lua.
	static const char *const names[] = {"new", "qset", "qtwist"};
	char p[256], buf[4096];
	if (!path(L, nargs, "/cmd", p)) return 0;
	int fd = open(p, 0);
	if (fd < 0) return 0;
	ssize n = read(fd, buf, sizeof buf - 1);
	close(fd);
	if (n <= 0) return 0;
	buf[n] = 0;
	for (const char *c = buf; *c;) {
		unsigned long seq = 0;
		while (*c >= '0' && *c <= '9') seq = seq * 10 + (unsigned long)(*c++ - '0');
		if (*c == ' ') c++;
		const char *word = c, *end = c;
		while (*end && *end != ' ' && *end != '\n') end++;
		while (*c && *c != '\n') c++;
		if (seq > last) {
			last = seq;
			for (int k = 0; k < (int)(sizeof names / sizeof names[0]); k++) {
				const char *a = word, *b = names[k];
				while (*b && *a == *b) a++, b++;
				if (*b || a != end) continue;
				int i;
				for (i = 0; i < NARGS; i++) cmd_args[i] = 0;
				for (i = 0; i < NARGS && *a == ' '; i++) {
					int v = 0;
					for (a++; *a >= '0' && *a <= '9'; a++) v = v > 255 ? 256 : v * 10 + (*a - '0');
					cmd_args[i] = v > 255 ? 255 : v;
				}
				return k + 1;
			}
		}
		if (*c) c++;
	}
	return 0;
}

int sidekick_skip(void *L) {
	last = 0;
	while (next_command(L, 1)) {
	}
	return 0;
}

int sidekick_poll(void *L) { return next_command(L, 4); }

// sidekick_arg(k, <255 pads>): the last polled command's argument k (1-NARGS), returned
// as that many values, which the script counts with select("#", ...).
#define ARG_PADS 255
int sidekick_arg(void *L) {
	size len;
	const u8 *k = arg(L, 1 + ARG_PADS, 1, &len);
	u8 c;
	if (!k || len != 1 || !peek(&c, k, 1) || c < '1' || c > '0' + NARGS) return 0;
	return cmd_args[c - '1'];
}

// Start the relay through its existing duplicate-safe launcher.
int sidekick_start(void *L) {
	size len;
	const u8 *script = arg(L, 1, 1, &len);
	char path[256];
	if (!script || len == 0 || len >= sizeof path || !peek(path, script, len)) return 0;
	path[len] = 0;
	int pid = fork();
	if (pid < 0) return 0;
	if (pid == 0) {
		char *const argv[] = {"sh", path, "start", 0};
		execv("/bin/sh", argv);
		_exit(127);
	}
	int status;
	return waitpid(pid, &status, 0) == pid && status == 0;
}

// ---- tick cost meter -------------------------------------------------------
// Thread CPU time, so a descheduled low-priority timer thread isn't counted as
// work. Lua has no CPU clock, so the script asks us. Called once per tick as
// sidekick_cpu(budget_ms): returns 1 if the CPU used since the previous call
// exceeded half the budget, else 0. A test may pass sidekick_cpu(budget, sim_ms)
// to supply the delta directly instead of reading the clock.

struct sk_ts {
	long tv_sec;
	long tv_nsec;
};
extern int clock_gettime(int, struct sk_ts *);
#define CLOCK_THREAD_CPUTIME_ID 3 // Linux value; the MPC is Linux

static int frame_nargs(const void *L) {
	struct state s;
	u8 *func;
	if (!peek(&s, L, sizeof s) || s.tt != LUA_THREAD || !peek(&func, s.ci, sizeof func)) {
		return -1;
	}
	long n = ((u8 *)s.top - func) / 16 - 1;
	return (n < 0 || n > 8) ? -1 : (int)n;
}

static long parse_uint(const u8 *p, size n) {
	long v = 0;
	for (size i = 0; i < n && p[i] >= '0' && p[i] <= '9'; i++) {
		v = v * 10 + (p[i] - '0');
	}
	return v;
}

int sidekick_cpu(void *L) {
	int na = frame_nargs(L);
	if (na < 1) {
		return 0;
	}
	size bl;
	const u8 *bs = arg(L, na, 1, &bl);
	if (!bs) {
		return 0;
	}
	long budget = parse_uint(bs, bl), delta;
	if (na >= 2) {
		size dl;
		const u8 *ds = arg(L, na, 2, &dl);
		if (!ds) {
			return 0;
		}
		delta = parse_uint(ds, dl);
	} else {
		static long last = 0;
		struct sk_ts t;
		if (clock_gettime(CLOCK_THREAD_CPUTIME_ID, &t)) {
			return 0;
		}
		long now = t.tv_sec * 1000000000L + t.tv_nsec;
		if (!last) {
			last = now;
			return 0;
		}
		delta = (now - last) / 1000000L;
		last = now;
	}
	return (delta * 2 > budget) ? 1 : 0;
}

// ---- startup notice (MpcSidekickBoot.lua) ----------------------------------
// Whether the add-in is loaded into this app start: after a cold boot the MPC app first
// starts without add-ins, and Open MPC's Addin Restore restarts it with them.
extern char *getenv(const char *);

int sidekick_preloaded(void *L) {
	(void)L;
	const char *p = getenv("LD_PRELOAD"), *want = "sidekick/panel.so";
	if (!p) return 0;
	for (; *p; p++) {
		int i = 0;
		while (want[i] && p[i] == want[i]) i++;
		if (!want[i]) return 1;
	}
	return 0;
}
