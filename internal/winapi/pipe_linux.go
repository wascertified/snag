//go:build linux

package winapi

import (
	"os"
	"path/filepath"
	"sync"
	"syscall"
)

type Pipe struct {
	Name string
	mu   sync.Mutex
	f    *os.File
	done bool
}

func NewPipe(name string) (*Pipe, error) {
	p := filepath.Join(os.TempDir(), name+".fifo")
	os.Remove(p)
	if err := syscall.Mkfifo(p, 0o600); err != nil {
		return nil, err
	}
	return &Pipe{Name: p}, nil
}

func (p *Pipe) Accept() error {
	f, err := os.OpenFile(p.Name, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	p.mu.Lock()
	if p.done {
		p.mu.Unlock()
		f.Close()
		return os.ErrClosed
	}
	p.f = f
	p.mu.Unlock()
	return nil
}

func (p *Pipe) Write(b []byte) (int, error) {
	p.mu.Lock()
	f := p.f
	p.mu.Unlock()
	if f == nil {
		return 0, os.ErrClosed
	}
	return f.Write(b)
}

func (p *Pipe) Close() error {
	p.mu.Lock()
	p.done = true
	f := p.f
	p.f = nil
	p.mu.Unlock()
	if f != nil {
		f.Close()
	} else {
		// Unblock any pending O_WRONLY open in Accept() by opening O_RDONLY|O_NONBLOCK.
		if rd, err := os.OpenFile(p.Name, os.O_RDONLY|syscall.O_NONBLOCK, 0); err == nil {
			rd.Close()
		}
	}
	return os.Remove(p.Name)
}
