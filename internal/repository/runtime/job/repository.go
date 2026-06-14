package job

import (
	"context"
	"errors"
	"time"

	"template-service/internal/infrastructure/database/postgres/transaction"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type repository struct {
	qp transaction.QuerierProvider
}

func NewRepository(qp transaction.QuerierProvider) Repository {
	return &repository{qp: qp}
}

func (r *repository) List(ctx context.Context, params ListParams) ([]*Job, error) {
	offset := (params.Page - 1) * params.PerPage

	rows, err := r.qp.GetQuerier(ctx).Query(
		ctx,
		listJobsQuery,
		params.JobType,
		params.Status,
		params.PerPage,
		offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	jobs := make([]*Job, 0, params.PerPage)
	for rows.Next() {
		var item Job
		if err := rows.Scan(
			&item.ID,                // 1
			&item.JobType,           // 2
			&item.Status,            // 3
			&item.Attempt,           // 4
			&item.MaxAttempt,        // 5
			&item.ScheduledAt,       // 6
			&item.StartedAt,         // 7
			&item.FinishedAt,        // 8
			&item.ProcessedItems, // 9
			&item.ErrorCount,        // 10
			&item.TargetDate,        // 11
			&item.ErrorMessage,      // 12
			&item.CreatedAt,         // 13
		); err != nil {
			return nil, err
		}
		jobs = append(jobs, &item)
	}

	return jobs, rows.Err()
}

func (r *repository) Count(ctx context.Context, params ListParams) (int, error) {
	var count int
	if err := r.qp.GetQuerier(ctx).QueryRow(ctx, countJobsQuery, params.JobType, params.Status).Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}

func (r *repository) FindByID(ctx context.Context, jobID uuid.UUID) (*Job, error) {
	var item Job
	err := r.qp.GetQuerier(ctx).QueryRow(ctx, findJobByIDQuery, jobID).Scan(
		&item.ID,                // 1
		&item.JobType,           // 2
		&item.Status,            // 3
		&item.Attempt,           // 4
		&item.MaxAttempt,        // 5
		&item.ScheduledAt,       // 6
		&item.StartedAt,         // 7
		&item.FinishedAt,        // 8
		&item.ProcessedItems, // 9
		&item.ErrorCount,        // 10
		&item.TargetDate,        // 11
		&item.ErrorMessage,      // 12
		&item.CreatedAt,         // 13
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &item, nil
}

func (r *repository) CreateRunning(ctx context.Context, jobType string, targetDate *time.Time) (*Job, error) {
	var item Job
	if err := r.qp.GetQuerier(ctx).QueryRow(ctx, createRunningJobQuery,
		jobType,    // $1
		targetDate, // $2
	).Scan(
		&item.ID,                // 1
		&item.JobType,           // 2
		&item.Status,            // 3
		&item.Attempt,           // 4
		&item.MaxAttempt,        // 5
		&item.ScheduledAt,       // 6
		&item.StartedAt,         // 7
		&item.FinishedAt,        // 8
		&item.ProcessedItems, // 9
		&item.ErrorCount,        // 10
		&item.TargetDate,        // 11
		&item.ErrorMessage,      // 12
		&item.CreatedAt,         // 13
	); err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *repository) MarkCompleted(ctx context.Context, jobID uuid.UUID) error {
	_, err := r.qp.GetQuerier(ctx).Exec(ctx, markCompletedJobQuery, jobID /* $1 */)
	return err
}

func (r *repository) MarkFailed(ctx context.Context, jobID uuid.UUID, errorMessage string) error {
	_, err := r.qp.GetQuerier(ctx).Exec(ctx, markFailedJobQuery,
		jobID,        // $1
		errorMessage, // $2
	)
	return err
}

func (r *repository) UpdateMetrics(ctx context.Context, jobID uuid.UUID, processedAccounts int, errorCount int) error {
	_, err := r.qp.GetQuerier(ctx).Exec(ctx, updateJobMetricsQuery,
		jobID,             // $1
		processedAccounts, // $2
		errorCount,        // $3
	)
	return err
}
