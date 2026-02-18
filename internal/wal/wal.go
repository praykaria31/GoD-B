package wal

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const BufferLimit = 5
const FlushInterval = 2*time.Second

// write ahead logger
type WALManager struct {
	mu           sync.Mutex
	activeBuffer []string
	logDir       string
	flushCh      chan []string // chanel to send buffers to be flushed
	doneCh       chan struct{} // chanel to signal shutdown
	wg           sync.WaitGroup
}

// creates a new wal manager ( nothign but the wal itself with all it's utility )
func NewWAL(logDir, dbName string) (*WALManager, error) {
	// create log directory if it do not  exist ===> in case user opts for create database.
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log dir: %w", err)
	}

	// format and clear dbName to prevent directory traversal or invalid chars
	baseName := filepath.Base(dbName)
	if baseName == "." || baseName == "/" {
		return nil, fmt.Errorf("invalid database name")
	}

	w := &WALManager{
		activeBuffer: make([]string, 0, BufferLimit),
		logDir:       filepath.Join(logDir, baseName+".log"), //  full path here
		flushCh:      make(chan []string, 2),                 // buffer size 2 for the two go routines/buffers to flush
		doneCh:       make(chan struct{}),
	}

	w.wg.Add(1)
	go w.flushLoop()

	return w, nil
}

//  appends a log entry to the active buffer
func (w *WALManager) Write(entry string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	// apend to active buffer
	w.activeBuffer = append(w.activeBuffer, entry)

	//  buffer is full ====> swap
	if len(w.activeBuffer) >= BufferLimit {
		w.swapBuffers()
	}
}

// swapBuffers moves the active buffer to the flush channel and creates a new active buffer

// callers must hold the lock
func (w *WALManager) swapBuffers() {
	if len(w.activeBuffer) == 0 {
		return
	}

	// send current buffer to flush mechanism
	// We make a copy or just send the slice since we will replace w.activeBuffer
	toFlush := w.activeBuffer
	w.activeBuffer = make([]string, 0, BufferLimit)

	// non-blocking send if possible but here we want to ensure it's queued
	// if flushCh is full ====> (consumer slow) this might block providing backpressure
	w.flushCh <- toFlush
}

// close ensures all data is flushed and locks released
func (w *WALManager) Close() {
	w.mu.Lock()
	w.swapBuffers() // flush any remaining items
	w.mu.Unlock()

	close(w.flushCh)
	w.wg.Wait()
}

// flushLoop runs in a background goroutine to write logs to disk
func (w *WALManager) flushLoop() {
	defer w.wg.Done()

	// w.logDir now holds the path to the log file
	logFilePath := w.logDir

	// we open the file once and keep it open OR open append close each time
	// keeping it open is better for performance
	f, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("Error opening WAL file: %v\n", err)
		return
	}
	defer f.Close()

	for chunk := range w.flushCh {
		for _, entry := range chunk {
			if _, err := f.WriteString(entry + "\n"); err != nil {
				fmt.Printf("Error writing to WAL: %v\n", err)
			}
		}
		// sync to disk to ensure durability.
		f.Sync()
	}
}

// reads all logs from the WAL file ===> will be used to create the B+ Tree from WAl replay
func (w *WALManager) ReadLogs() ([]string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	// w.logDir is the full path to the log file content if ===> if not exists return nil 
	if _, err := os.Stat(w.logDir); os.IsNotExist(err) {
		return []string{}, nil
	}

	file, err := os.Open(w.logDir)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var logs []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		logs = append(logs, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return logs, nil
}
