package lock

import (
	"fmt"
	"os"
	"sync"
	"time"
)

type FileMeta struct {
	Path    string
	ModTime time.Time
	Size    int64
}

type OptimisticLock struct {
	mu    sync.RWMutex
	cache map[string]FileMeta
}

func NewOptimisticLock() *OptimisticLock {
	return &OptimisticLock{cache: make(map[string]FileMeta)}
}

func (l *OptimisticLock) Read(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	l.mu.Lock()
	l.cache[path] = FileMeta{
		Path:    path,
		ModTime: info.ModTime(),
		Size:    info.Size(),
	}
	l.mu.Unlock()

	return data, nil
}

func (l *OptimisticLock) Write(path string, data []byte) error {
	l.mu.RLock()
	cached, ok := l.cache[path]
	l.mu.RUnlock()

	if ok {
		current, err := os.Stat(path)
		if err == nil {
			if !current.ModTime().Equal(cached.ModTime) || current.Size() != cached.Size {
				return fmt.Errorf("CONFLICT: file %s modified externally", path)
			}
		}
	}

	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return err
	}

	info, _ := os.Stat(path)
	l.mu.Lock()
	l.cache[path] = FileMeta{
		Path:    path,
		ModTime: info.ModTime(),
		Size:    info.Size(),
	}
	l.mu.Unlock()

	return nil
}

func (l *OptimisticLock) Invalidate(path string) {
	l.mu.Lock()
	delete(l.cache, path)
	l.mu.Unlock()
}
