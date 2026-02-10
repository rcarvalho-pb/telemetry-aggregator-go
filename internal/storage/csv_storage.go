package storage

import (
	"encoding/csv"
	"fmt"
	"os"
	"sync"
	"time"
)

type FileStorage struct {
	file   *os.File
	writer *csv.Writer
	mu     sync.Mutex
}

func NewFileStorage(path string) (*FileStorage, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	return &FileStorage{
		file:   f,
		writer: csv.NewWriter(f),
	}, nil
}

func (s *FileStorage) Save(res AggregateResult) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	row := []string{
		time.Now().Format(time.RFC3339),
		fmt.Sprintf("%.4f", res.Min),
		fmt.Sprintf("%.4f", res.Max),
		fmt.Sprintf("%.4f", res.Avg),
		fmt.Sprintf("%.4f", res.P95),
		fmt.Sprintf("%.4f", res.P99),
		fmt.Sprintf("%d", res.Count),
	}

	if err := s.writer.Write(row); err != nil {
		return err
	}

	s.writer.Flush()
	return s.writer.Error()
}

func (s *FileStorage) Close() error {
	s.writer.Flush()
	return s.file.Close()
}
