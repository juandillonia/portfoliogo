package letters

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"
)

const (
	// checkInterval es cada cuánto se buscan cartas que quedaron pendientes.
	checkInterval = time.Minute
	sendTimeout   = 30 * time.Second
)

// Estados del correo, para ver desde afuera si la lechuza anda.
const (
	MailNotReady = "sin configurar"
	MailWaiting  = "sin cartas por ahora"
	MailWorking  = "funciona"
	MailFailing  = "con problemas"
)

// Sender hace llegar una carta. Lo implementa el paquete mail.
type Sender interface {
	IsReady() bool
	Send(ctx context.Context, letter Letter) error
}

// Office es la oficina de correo: reparte las cartas en segundo plano para
// que quien escribe no tenga que esperar al servidor de mail.
type Office struct {
	store  *Store
	sender Sender
	bell   chan struct{}
	status atomic.Value
}

func NewOffice(store *Store, sender Sender) *Office {
	office := &Office{
		store:  store,
		sender: sender,
		bell:   make(chan struct{}, 1),
	}
	office.status.Store(MailWaiting)
	if !sender.IsReady() {
		office.status.Store(MailNotReady)
	}
	return office
}

// Status cuenta cómo salió el último envío.
func (o *Office) Status() string {
	return o.status.Load().(string)
}

// Ring avisa que hay una carta nueva.
func (o *Office) Ring() {
	select {
	case o.bell <- struct{}{}:
	default: // ya había un aviso sin atender
	}
}

// Run trabaja hasta que se apaga el servidor.
func (o *Office) Run(ctx context.Context) {
	if !o.sender.IsReady() {
		slog.Warn("mail sin configurar: las cartas quedan guardadas")
		return
	}
	// Si se reinició, quizás se corrigió lo que fallaba.
	if err := o.store.Retry(ctx); err != nil {
		slog.Error("no se pudieron reintentar las cartas", "error", err)
	}
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		o.deliverPending(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-o.bell:
		}
	}
}

func (o *Office) deliverPending(ctx context.Context) {
	pending, err := o.store.Pending(ctx)
	if err != nil {
		slog.Error("no se pudieron leer las cartas", "error", err)
		return
	}
	for _, letter := range pending {
		if err := o.deliver(ctx, letter); err != nil {
			slog.Error("no se pudo anotar el envío",
				"carta", letter.ID, "error", err)
		}
	}
}

func (o *Office) deliver(ctx context.Context, letter Letter) error {
	sendCtx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	if err := o.sender.Send(sendCtx, letter); err != nil {
		o.status.Store(MailFailing)
		wait := retryDelay(letter.Attempts)
		slog.Warn("la lechuza volvió con la carta",
			"carta", letter.ID, "reintento en", wait, "error", err)
		return o.store.MarkFailed(ctx, letter.ID, err, wait)
	}
	o.status.Store(MailWorking)
	slog.Info("carta entregada", "carta", letter.ID)
	return o.store.MarkSent(ctx, letter.ID)
}

// retryDelay espera cada vez más: 1, 2, 4, 8... minutos.
func retryDelay(attempts int) time.Duration {
	return time.Minute << attempts
}
