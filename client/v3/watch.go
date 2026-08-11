package v3

import (
	"context"
)

// ... (existing code)

func (w *watchGrpcStream) run() {
	for {
		select {
		case resp, ok := <-w.resps:
			if !ok {
				return
			}
			select {
			case w.out <- resp:
			case <-w.ctx.Done():
				return
			}
		case <-w.ctx.Done():
			return
		}
	}
}
