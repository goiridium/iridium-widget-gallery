package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/notification"

	gallery "github.com/goiridium/iridium-widget-gallery"
)

// demo is the in-memory state the demo's actions change. A real app keeps
// this in its database; the widgets read it through their Fn callbacks.
var demo = newDemoState()

type demoState struct {
	mu         sync.Mutex
	started    time.Time
	secret     string
	rotated    time.Time
	restarting map[string]time.Time
	done       map[string]bool
	orders     int
	events     []gallery.Event
	orderStep  int
	scanFixed  bool
	billingOK  bool
}

func newDemoState() *demoState {
	s := &demoState{}
	s.reset()
	return s
}

func (s *demoState) reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.started = now
	s.secret = "sk_live_51NbqK2eZvKYlo2C7F3A"
	s.rotated = time.Time{}
	s.restarting = map[string]time.Time{}
	s.done = map[string]bool{"Create your account": true, "Install the licence": true}
	s.orders = 3902
	s.orderStep = 2
	s.scanFixed = false
	s.billingOK = false
	s.events = []gallery.Event{
		gallery.NewEvent("Invoice INV-2041 paid", now.Add(-4*time.Minute)).WithKey("inv-2041").
			WithDescription("$1,240.00 by card ending 4242").WithIcon(icons.Receipt, gallery.ToneSuccess),
		gallery.NewEvent("Deployed v2.14.0 to production", now.Add(-38*time.Minute)).WithKey("deploy-2140").
			By("Priya Raman").WithIcon(icons.Rocket, gallery.TonePrimary),
		gallery.NewEvent("Failed sign-in attempts", now.Add(-2*time.Hour)).WithKey("signin-9").
			WithDescription("5 attempts for ops@acme.test from 203.0.113.9").WithIcon(icons.ShieldAlert, gallery.ToneWarning),
		gallery.NewEvent("New customer: Northwind Traders", now.Add(-26*time.Hour)).WithKey("cust-88").
			By("Sam Okafor").WithIcon(icons.UserPlus, gallery.ToneInfo),
		gallery.NewEvent("Backup completed", now.Add(-3*24*time.Hour)).WithKey("backup-31").WithTone(gallery.ToneNeutral),
	}
}

func (s *demoState) with(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn()
}

// Overview //

// addOrder records a simulated order and its timeline entry.
func (s *demoState) addOrder() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.orders++
	event := gallery.NewEvent(fmt.Sprintf("Order #%d placed", 10000+s.orders), time.Now()).
		WithKey(fmt.Sprintf("order-%d", s.orders)).
		WithDescription("3 items · $86.40").WithIcon(icons.ShoppingCart, gallery.TonePrimary)
	s.events = append([]gallery.Event{event}, s.events...)
	return s.orders
}

func (s *demoState) timeline() []gallery.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]gallery.Event(nil), s.events...)
}

func (s *demoState) dismissEvent(key string) {
	s.with(func() {
		kept := s.events[:0]
		for _, e := range s.events {
			if e.Key != key {
				kept = append(kept, e)
			}
		}
		s.events = kept
	})
}

func (s *demoState) orderCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.orders
}

func (s *demoState) restart(service string) {
	s.with(func() { s.restarting[service] = time.Now().Add(8 * time.Second) })
}

func (s *demoState) isRestarting(service string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return time.Now().Before(s.restarting[service])
}

// Licensing //

func (s *demoState) rotateSecret() {
	key := make([]byte, 10)
	_, _ = rand.Read(key)
	s.with(func() {
		s.secret = "sk_live_" + strings.ToUpper(hex.EncodeToString(key))
		s.rotated = time.Now()
	})
}

func (s *demoState) credentials() (string, time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.secret, s.rotated
}

// Workflows //

func (s *demoState) isDone(task string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.done[task]
}

func (s *demoState) setDone(task string, done bool) {
	s.with(func() { s.done[task] = done })
}

var orderSteps = []string{"Placed", "Paid", "Packed", "Shipped", "Delivered"}

func (s *demoState) order() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.orderStep
}

// advanceOrder moves the order to its next step, or past the last one once
// it is delivered.
func (s *demoState) advanceOrder() {
	s.with(func() {
		if s.orderStep < len(orderSteps) {
			s.orderStep++
		}
	})
}

func (s *demoState) scanPassed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.scanFixed
}

func (s *demoState) fixScan() {
	s.with(func() { s.scanFixed = true })
}

func (s *demoState) resolveBilling() {
	s.with(func() { s.billingOK = true })
}

func (s *demoState) billingResolved() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.billingOK
}

// toast sends a notification to the user who ran an action.
func toast(ctx *gallery.ActionCtx, title, description string, tone gallery.Tone) {
	n := notification.New(title).Description(description)
	switch tone {
	case gallery.ToneSuccess:
		n.Success()
	case gallery.ToneWarning:
		n.Warning()
	case gallery.ToneDanger:
		n.Danger()
	default:
		n.Info()
	}
	n.Send(ctx)
}
