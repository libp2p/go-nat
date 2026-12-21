package nat

import (
	"sync"
	"testing"
)

func TestRandomPortConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				p := randomPort()
				if p < 10000 || p >= 65535 {
					t.Errorf("port out of expected range: %d", p)
				}
			}
		}()
	}
	wg.Wait()
}
