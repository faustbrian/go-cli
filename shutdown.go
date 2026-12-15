package cli

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

// ErrSignal is the default cancellation cause when no signal cause is supplied.
var ErrSignal = errors.New("shutdown signal received")

// ShutdownAction describes a caller-owned signal policy transition.
type ShutdownAction uint8

const (
	// ShutdownGraceful means the first signal canceled the graceful context.
	ShutdownGraceful ShutdownAction = iota + 1
	// ShutdownForced means a repeated signal requested forced termination.
	ShutdownForced
	// ShutdownAlreadyForced means forced termination was already requested.
	ShutdownAlreadyForced
)

// ShutdownController translates caller-delivered signals without registering
// process signal handlers or starting goroutines. The application remains
// responsible for signal.Notify/signal.Stop, waiting and forced process exit.
// Construct with NewShutdownController; methods are synchronized and nil-safe,
// but a non-nil zero value is not usable. Do not copy after construction.
type ShutdownController struct {
	context context.Context
	cancel  context.CancelCauseFunc
	forced  chan struct{}
	mu      sync.Mutex
	count   uint64
	closed  bool
}

// NewShutdownController derives a cancel-cause context; nil parent is an
// ErrInternal-compatible construction error. Call Close to release it even when
// no signal arrives. Parent cancellation does not close the Forced channel.
func NewShutdownController(parent context.Context) (*ShutdownController, error) {
	if parent == nil {
		return nil, newInternalError("create shutdown controller with nil context", nil)
	}
	ctx, cancel := context.WithCancelCause(parent)

	return &ShutdownController{
		context: ctx,
		cancel:  cancel,
		forced:  make(chan struct{}),
	}, nil
}

// Context returns the graceful cancellation context.
func (controller *ShutdownController) Context() context.Context {
	if controller == nil {
		return nil
	}

	return controller.context
}

// Forced returns the controller-owned channel closed by the second signal,
// never by Close/parent cancellation. Callers only receive; nil receiver returns nil.
func (controller *ShutdownController) Forced() <-chan struct{} {
	if controller == nil {
		return nil
	}

	return controller.forced
}

// Signal applies first-cancel/second-forced policy with nil cause replaced by
// ErrSignal. The first cancellation cause wins. It never exits or stops work;
// ShutdownAlreadyForced also describes nil/closed receivers and is not proof
// that Forced closed. Repeated calls are safe alongside Close.
func (controller *ShutdownController) Signal(cause error) ShutdownAction {
	if controller == nil {
		return ShutdownAlreadyForced
	}
	if cause == nil {
		cause = ErrSignal
	}
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if controller.closed {
		return ShutdownAlreadyForced
	}
	controller.count++
	switch controller.count {
	case 1:
		controller.cancel(cause)
		return ShutdownGraceful
	case 2:
		close(controller.forced)
		return ShutdownForced
	default:
		return ShutdownAlreadyForced
	}
}

// Close idempotently cancels/releases the derived context and rejects later
// signal transitions. It does not close Forced, wait for work or stop signal.Notify;
// the application owns those operations. Nil receiver is a no-op.
func (controller *ShutdownController) Close() {
	if controller == nil {
		return
	}
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if controller.closed {
		return
	}
	controller.closed = true
	controller.cancel(context.Canceled)
}

// NotifyContext is an opt-in executable-boundary helper for main. It returns a
// copy of parent that is canceled on the first SIGINT or SIGTERM, so Run
// reports cancellation with its configured status (130 by default). It uses
// signal.NotifyContext, which registers process signal handlers and starts a
// watcher goroutine. Once ctx is done, for a signal or parent cancellation,
// NotifyContext stops that registration from a context.AfterFunc goroutine, so
// a later SIGINT or SIGTERM gets the default action and terminates a process
// stuck in cleanup. A signal arriving in the brief window before the
// registration is released is absorbed; send it again. stop releases the
// registration early and is safe to call more than once; call it before Exit,
// which skips deferred calls. Use ShutdownController instead for a custom
// graceful-then-forced policy or tests. A nil parent panics, as with
// signal.NotifyContext.
func NotifyContext(parent context.Context) (ctx context.Context, stop context.CancelFunc) {
	ctx, stop = signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop)
	return ctx, stop
}

// Exit is an opt-in executable-boundary helper that ends the process with
// result.ExitCode. Call it only as the last statement of main: os.Exit runs no
// deferred functions, so release signal registrations, files and other
// resources before calling it. Library and handler code should return errors.
func Exit(result Result) {
	os.Exit(result.ExitCode)
}
