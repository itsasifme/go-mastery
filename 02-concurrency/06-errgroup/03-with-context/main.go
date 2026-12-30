// With context: stop the other jobs when one fails.
//
// Several regions download their part of a report in chunks. "eu" fails
// early.
//
// Problem: with a plain errgroup (see 01-basic), the other jobs keep
// running until they finish, even though the report already failed.
//
// Fix: errgroup.WithContext gives a ctx that's cancelled as soon as any job
// returns an error, so the others stop. Wait returns eu's error, not the
// context.Canceled the others return.
//
// Real use:
//   - build one report from several regions with
//     http.NewRequestWithContext(ctx, ...). If one fails, cancel the rest.
//   - upload a big file in parts. If one part fails, stop the others.
//
// Run: go run ./02-concurrency/06-errgroup/03-with-context
package main

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

const (
	chunkTime  = 50 * time.Millisecond
	chunkCount = 10 // chunks in a full download
	neverFail  = -1 // failAt value for a download that works
)

func main() {
	const euFailAt = 3 // eu fails when it reaches this chunk

	g, ctx := errgroup.WithContext(context.Background())
	g.Go(func() error { return download(ctx, "us", neverFail) })
	g.Go(func() error { return download(ctx, "eu", euFailAt) })
	g.Go(func() error { return download(ctx, "asia", neverFail) })

	if err := g.Wait(); err != nil {
		fmt.Println("report failed:", err)
		return
	}
	fmt.Println("report ready")
}

// download fetches one region's data chunk by chunk. It fails when it
// reaches chunk failAt, and stops early if ctx is cancelled.
func download(ctx context.Context, region string, failAt int) error {
	for chunk := range chunkCount {
		if chunk == failAt {
			return fmt.Errorf("%s: server returned 500 at chunk %d", region, chunk)
		}

		select {
		case <-time.After(chunkTime): // simulate downloading one chunk
		case <-ctx.Done():
			fmt.Printf("%s: stopped after %d of %d chunks\n", region, chunk, chunkCount)
			return ctx.Err()
		}
	}
	fmt.Println(region, "done")
	return nil
}
