package application

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
	"github.com/maxence-charriere/status-pulse/internal/domain/port"
)

type ImportUseCase struct {
	serviceUC *ServiceUseCase
	domainRepo port.DomainRepository
	auditRepo  port.AuditLogRepository
	logger     *zap.Logger
}

func NewImportUseCase(
	serviceUC *ServiceUseCase,
	domainRepo port.DomainRepository,
	auditRepo port.AuditLogRepository,
	logger *zap.Logger,
) *ImportUseCase {
	return &ImportUseCase{
		serviceUC:  serviceUC,
		domainRepo: domainRepo,
		auditRepo:  auditRepo,
		logger:     logger,
	}
}

type ImportResult struct {
	Success int            `json:"success"`
	Failed  int            `json:"failed"`
	Skipped int            `json:"skipped"`
	Errors  []ImportError  `json:"errors,omitempty"`
}

type ImportError struct {
	Row    int    `json:"row"`
	Reason string `json:"reason"`
}

// ImportServicesCSV parses a CSV with columns: name, category, domain, poll_interval_minutes, notify_emails (semicolon-separated).
func (uc *ImportUseCase) ImportServicesCSV(ctx context.Context, reader io.Reader, actorEmail string) (*ImportResult, error) {
	r := csv.NewReader(reader)
	result := &ImportResult{}

	// Skip header.
	if _, err := r.Read(); err != nil {
		return nil, fmt.Errorf("read CSV header: %w", err)
	}

	row := 1
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		row++
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: row, Reason: err.Error()})
			continue
		}

		if len(record) < 5 {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: row, Reason: "expected at least 5 columns"})
			continue
		}

		interval, err := strconv.Atoi(strings.TrimSpace(record[3]))
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: row, Reason: fmt.Sprintf("invalid interval: %s", record[3])})
			continue
		}

		emails := splitEmails(record[4])
		svc := &entity.Service{
			Name:                strings.TrimSpace(record[0]),
			Category:            strings.TrimSpace(record[1]),
			Domain:              strings.TrimSpace(record[2]),
			PollIntervalMinutes: interval,
			NotifyEmails:        emails,
		}

		if err := uc.serviceUC.Create(ctx, svc, actorEmail); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: row, Reason: err.Error()})
			continue
		}
		result.Success++
	}

	return result, nil
}

// ImportServicesJSON parses a JSON array of service objects.
func (uc *ImportUseCase) ImportServicesJSON(ctx context.Context, reader io.Reader, actorEmail string) (*ImportResult, error) {
	var services []struct {
		Name                string   `json:"name"`
		Category            string   `json:"category"`
		Domain              string   `json:"domain"`
		PollIntervalMinutes int      `json:"poll_interval_minutes"`
		NotifyEmails        []string `json:"notify_emails"`
	}

	if err := json.NewDecoder(reader).Decode(&services); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}

	result := &ImportResult{}
	for i, s := range services {
		svc := &entity.Service{
			Name:                s.Name,
			Category:            s.Category,
			Domain:              s.Domain,
			PollIntervalMinutes: s.PollIntervalMinutes,
			NotifyEmails:        s.NotifyEmails,
		}
		if err := uc.serviceUC.Create(ctx, svc, actorEmail); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: i + 1, Reason: err.Error()})
			continue
		}
		result.Success++
	}

	return result, nil
}

// ImportDomainsCSV parses a CSV with columns: domain, notify_emails (semicolon-separated).
func (uc *ImportUseCase) ImportDomainsCSV(ctx context.Context, reader io.Reader, actorEmail string) (*ImportResult, error) {
	r := csv.NewReader(reader)
	result := &ImportResult{}

	if _, err := r.Read(); err != nil {
		return nil, fmt.Errorf("read CSV header: %w", err)
	}

	row := 1
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		row++
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: row, Reason: err.Error()})
			continue
		}

		if len(record) < 2 {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: row, Reason: "expected at least 2 columns"})
			continue
		}

		domainName := strings.TrimSpace(record[0])

		// Check if domain already exists.
		existing, err := uc.domainRepo.GetByDomain(ctx, domainName)
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: row, Reason: err.Error()})
			continue
		}
		if existing != nil {
			result.Skipped++
			continue
		}

		d := &entity.Domain{
			Domain:       domainName,
			NotifyEmails: splitEmails(record[1]),
		}
		if err := uc.domainRepo.Create(ctx, d); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: row, Reason: err.Error()})
			continue
		}

		afterData, _ := json.Marshal(d)
		uc.auditRepo.Create(ctx, &entity.AuditLog{
			EntityType: "domain",
			EntityID:   d.ID,
			Action:     entity.AuditCreate,
			ActorEmail: actorEmail,
			AfterData:  afterData,
		})

		result.Success++
	}

	return result, nil
}

// ImportDomainsJSON parses a JSON array of domain objects.
func (uc *ImportUseCase) ImportDomainsJSON(ctx context.Context, reader io.Reader, actorEmail string) (*ImportResult, error) {
	var domains []struct {
		Domain       string   `json:"domain"`
		NotifyEmails []string `json:"notify_emails"`
	}

	if err := json.NewDecoder(reader).Decode(&domains); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}

	result := &ImportResult{}
	for i, item := range domains {
		existing, err := uc.domainRepo.GetByDomain(ctx, item.Domain)
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: i + 1, Reason: err.Error()})
			continue
		}
		if existing != nil {
			result.Skipped++
			continue
		}

		d := &entity.Domain{
			Domain:       item.Domain,
			NotifyEmails: item.NotifyEmails,
		}
		if err := uc.domainRepo.Create(ctx, d); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: i + 1, Reason: err.Error()})
			continue
		}

		afterData, _ := json.Marshal(d)
		uc.auditRepo.Create(ctx, &entity.AuditLog{
			EntityType: "domain",
			EntityID:   d.ID,
			Action:     entity.AuditCreate,
			ActorEmail: actorEmail,
			AfterData:  afterData,
		})

		result.Success++
	}

	return result, nil
}

func splitEmails(s string) []string {
	parts := strings.Split(s, ";")
	var emails []string
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			emails = append(emails, trimmed)
		}
	}
	return emails
}
