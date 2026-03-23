package main

import (
	"testing"
	"time"
)

func TestJobProcess(t *testing.T) {
	job := Job{
		ID:      1,
		Message: "Test job",
	}

	start := time.Now()
	job.Process()
	elapsed := time.Since(start)

	if elapsed < 1*time.Second {
		t.Errorf("Job processed too quickly: %v", elapsed)
	}
}
