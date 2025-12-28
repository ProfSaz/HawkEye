package unit

import (
	"testing"

	"github.com/profsaz/hawk-eye-aggregator/internal/fetcher"
)

func TestWorkerPoolCreation(t *testing.T) {
	pool := fetcher.NewWorkerPool(10, 100)

	if pool == nil {
		t.Fatal("Expected worker pool to be created")
	}

	if pool.QueueSize() != 0 {
		t.Errorf("Expected queue size 0, got %d", pool.QueueSize())
	}
}

func TestFetchJobStructure(t *testing.T) {
	job := fetcher.FetchJob{
		Chain:   "ethereum",
		Address: "0x123",
		Token:   "usdc",
	}

	if job.Chain != "ethereum" {
		t.Errorf("Expected chain ethereum, got %s", job.Chain)
	}

	if job.Token != "usdc" {
		t.Errorf("Expected token usdc, got %s", job.Token)
	}
}
