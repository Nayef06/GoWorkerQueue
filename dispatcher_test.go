package main

import (
	"testing"
	"time"
)

func TestDispatcher(t *testing.T) {
	dispatcher := NewDispatcher(2, 5)
	dispatcher.Start()

	totalJobs := 5

	for i := 0; i < totalJobs; i++ {
		job := Job{
			ID:      i,
			Message: "Test",
		}
		dispatcher.Submit(job)
	}

	time.Sleep(2 * time.Second) // allow jobs to complete
	dispatcher.Stop()
}

func TestGracefulShutdown(t *testing.T) {
	dispatcher := NewDispatcher(2, 10)
	dispatcher.Start()

	go func() {
		for i := 0; i < 10; i++ {
			dispatcher.Submit(Job{ID: i, Message: "Test"})
			time.Sleep(100 * time.Millisecond)
		}
	}()

	time.Sleep(1 * time.Second) // let a few jobs run
	dispatcher.Stop()

	// No panics, deadlocks, or unprocessed jobs expected
}
