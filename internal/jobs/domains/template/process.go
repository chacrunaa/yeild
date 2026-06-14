package template

import (
	"context"
	"fmt"
	"sync/atomic"

	cfgconst "template-service/internal/constants/business/runtime"
	"template-service/internal/constants/business/runtime/message"
	com "template-service/internal/constants/technical"

	outboxtypes "template-service/internal/infrastructure/integration/inbound/http/dto/runtime"
	notificationdto "template-service/internal/infrastructure/integration/outbound/domains/notification/dto"

	"github.com/google/uuid"
)

func (j *Job) run(ctx context.Context) error {
	events, err := j.outbox.ListPending(ctx, j.batchSize)
	if err != nil {
		return err
	}

	var (
		processed atomic.Int64
		sent      atomic.Int64
		failed    atomic.Int64
	)

	for _, event := range events {
		j.processEvent(ctx, event, &processed, &sent, &failed)
	}

	j.logg.AppInfo(message.TemplateCycleCompletedLog,
		com.JobName, j.name,
		com.Processed, processed.Load(),
		com.Sent, sent.Load(),
		com.Errors, failed.Load(),
	)

	if j.runtimeJobID != nil {
		writeCtx, cancel := context.WithTimeout(context.Background(), cfgconst.DefaultJobMetricsWriteTimeout)
		defer cancel()
		if mErr := j.runtimeJobs.UpdateMetrics(writeCtx, *j.runtimeJobID, int(processed.Load()), int(failed.Load())); mErr != nil {
			j.logg.AppError(message.TemplateMetricsUpdateFailedLog, mErr, com.JobName, j.name)
		}
	}

	return nil
}

// processEvent handles a single runtime.outbox record: builds a generic
// NotifyRequest and delivers it through the notification port. While the notification
// domain is not implemented, Notify returns ErrNotImplemented — the record goes to retry.
func (j *Job) processEvent(ctx context.Context, event *outboxtypes.PendingEvent, processed, sent, failed *atomic.Int64) {
	defer func() {
		if rec := recover(); rec != nil {
			j.logg.AppError(message.TemplatePanicLog, fmt.Errorf("%v", rec), com.JobName, j.name)
			failed.Add(1)
		}
	}()

	processed.Add(1)

	req := &notificationdto.NotifyRequest{
		EventType: event.EventType,
		Payload:   event.Payload,
	}

	if sendErr := j.notification.Notify(ctx, req); sendErr != nil {
		j.handleFailure(ctx, event.ID, sendErr, j.maxAttempts, failed)
		return
	}

	if markErr := j.outbox.MarkSent(ctx, event.ID); markErr != nil {
		failed.Add(1)
		return
	}
	sent.Add(1)
}

func (j *Job) handleFailure(ctx context.Context, eventID uuid.UUID, cause error, maxAttempts int, failed *atomic.Int64) {
	_ = j.outbox.MarkFailed(ctx, eventID, cause.Error(), maxAttempts)
	failed.Add(1)
}
