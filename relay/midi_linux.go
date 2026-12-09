package main

// Sidekick's own MIDI port on the MPC: an ALSA sequencer client and port named "MPC Sidekick".
// The MPC subscribes to new ports by itself, and the controller script (whose .ini names this
// port) binds its CCs to the Q-Links, so the MPC applies them exactly like its own knobs.
// Raw /dev/snd/seq ioctls, no cgo, so the relay stays a static binary.

import (
	"encoding/binary"
	"fmt"
	"sync"
	"syscall"
	"unsafe"
)

type seqPort struct {
	mu     sync.Mutex
	fd     int
	client byte
	port   byte
}

func seqIoctl(fd int, dir, nr, size uintptr, p unsafe.Pointer) error {
	req := dir<<30 | size<<16 | 'S'<<8 | nr
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, uintptr(p)); e != 0 {
		return e
	}
	return nil
}

// OpenMidiPort registers the port. Its sizes and offsets are the arm64/amd64 layouts of
// struct snd_seq_client_info (188 bytes) and struct snd_seq_port_info (168 bytes).
func OpenMidiPort() (MidiOut, error) {
	fd, err := syscall.Open("/dev/snd/seq", syscall.O_RDWR|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	fail := func(what string, err error) (MidiOut, error) {
		syscall.Close(fd)
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	var client int32
	if err := seqIoctl(fd, 2, 0x01, 4, unsafe.Pointer(&client)); err != nil { // CLIENT_ID
		return fail("client id", err)
	}
	ci := make([]byte, 188)
	binary.LittleEndian.PutUint32(ci[0:], uint32(client))
	binary.LittleEndian.PutUint32(ci[4:], 1) // USER_CLIENT
	copy(ci[8:72], midiPortName)
	if err := seqIoctl(fd, 1, 0x11, 188, unsafe.Pointer(&ci[0])); err != nil { // SET_CLIENT_INFO
		return fail("client name", err)
	}
	pi := make([]byte, 168)
	pi[0] = byte(client)
	copy(pi[2:66], midiPortName)
	binary.LittleEndian.PutUint32(pi[68:], 1|1<<5)                             // CAP_READ | CAP_SUBS_READ
	binary.LittleEndian.PutUint32(pi[72:], 1<<1|1<<16|1<<20)                   // MIDI_GENERIC | SOFTWARE | APPLICATION
	binary.LittleEndian.PutUint32(pi[76:], 16)                                 // midi_channels
	if err := seqIoctl(fd, 3, 0x20, 168, unsafe.Pointer(&pi[0])); err != nil { // CREATE_PORT
		return fail("create port", err)
	}
	return &seqPort{fd: fd, client: byte(client), port: pi[1]}, nil
}

// CC sends a control change to the port's subscribers, at once (no queue).
func (s *seqPort) CC(ch, cc, val byte) error {
	ev := make([]byte, 28) // struct snd_seq_event
	ev[0] = 10             // SNDRV_SEQ_EVENT_CONTROLLER
	ev[3] = 253            // SNDRV_SEQ_QUEUE_DIRECT
	ev[12], ev[13] = s.client, s.port
	ev[14], ev[15] = 254, 253 // to subscribers
	ev[16] = ch & 15
	binary.LittleEndian.PutUint32(ev[20:], uint32(cc&127))
	binary.LittleEndian.PutUint32(ev[24:], uint32(val&127))
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := syscall.Write(s.fd, ev)
	return err
}
