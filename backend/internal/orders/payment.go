package orders

import (
	"context"
	"crypto/rand"
	"errors"
)

// Payments is the only thing checkout knows about paying. A real provider
// (for example Stripe in test mode) could replace Simulated without touching checkout.
type Payments interface {
	Charge(ctx context.Context, cents int, method string) (reference string, err error)
}

var ErrDeclined = errors.New("payment declined")

// Simulated approves "test-ok" and declines everything else. No real money, no card numbers.
type Simulated struct{}

func (Simulated) Charge(_ context.Context, _ int, method string) (string, error) {
	if method != "test-ok" {
		return "", ErrDeclined
	}
	return "sim_" + rand.Text(), nil
}
