package usecase

import (
	"context"
	"fmt"
	"time"

	channelmodels "github.com/passwordhash/cascade-hub-bot/internal/channel/models"
	pubdomain "github.com/passwordhash/cascade-hub-bot/internal/publication/domain"
	pubmodels "github.com/passwordhash/cascade-hub-bot/internal/publication/models"
	reportdomain "github.com/passwordhash/cascade-hub-bot/internal/report/domain"
	reportmodels "github.com/passwordhash/cascade-hub-bot/internal/report/models"
)

type PrepareUseCase struct {
	slots     slotRepository
	reports   reportRepository
	summaries summaryPreparationRepository
}

type Prepared struct {
	Slot         pubmodels.Slot
	Lead         *reportmodels.Report
	SummaryParts []string
}

func NewPrepareUseCase(slots slotRepository, reports reportRepository, summaries summaryPreparationRepository) *PrepareUseCase {
	return &PrepareUseCase{slots: slots, reports: reports, summaries: summaries}
}

func (u *PrepareUseCase) Prepare(ctx context.Context, channelID int64, scheduledAt time.Time, settings channelmodels.Schedule) (Prepared, error) {
	slot, err := u.slots.Create(ctx, channelID, scheduledAt)
	if err != nil {
		return Prepared{}, err
	}
	if slot.State != pubmodels.StatePlanned {
		return Prepared{}, fmt.Errorf("publication slot is %s, preparation refused", slot.State)
	}
	history, err := u.slots.GetSlots(ctx, pubmodels.GetSlotsFilters{ChannelID: &channelID, State: []pubmodels.State{pubmodels.StatePublished}})
	if err != nil {
		return Prepared{}, err
	}
	var source *pubmodels.Slot
	for i := range history {
		if history[i].PublishedAt != nil && (source == nil || history[i].PublishedAt.After(*source.PublishedAt)) {
			source = &history[i]
		}
	}
	if source == nil {
		return prepareWithoutReports(slot, settings), nil
	}
	if err = u.reports.CreateSnapshot(ctx, slot.ID, source.ID); err != nil {
		return Prepared{}, err
	}
	id := slot.ID
	snapshots, err := u.reports.GetSnapshots(ctx, reportmodels.GetSnapshotsFilters{EditionSlotID: &id})
	if err != nil {
		return Prepared{}, err
	}
	snapshotReports := make([]reportmodels.Report, 0, len(snapshots))
	for _, snapshot := range snapshots {
		snapshotReports = append(snapshotReports, reportmodels.Report{AuthorID: snapshot.AuthorID, Author: snapshot.Author, Text: snapshot.Text})
	}
	prepared := prepareWithoutReports(slot, settings)
	if settings.LeadEnabled && prepared.Lead == nil {
		if slot.LeadUserID == nil {
			lead, err := SelectLead(snapshotReports, previousLead(source))
			if err != nil {
				return Prepared{}, err
			}
			var leadID *int64
			if lead != nil {
				leadID = &lead.AuthorID
			}
			slot, err = u.slots.SetLead(ctx, slot.ID, leadID)
			if err != nil {
				return Prepared{}, err
			}
		}
		prepared.Slot = slot
		if slot.LeadUserID != nil {
			prepared.Lead = findLeadReport(snapshotReports, *slot.LeadUserID)
			if prepared.Lead == nil {
				prepared.Slot.LeadUserID = nil
			}
		}
	}
	parts := pubdomain.RenderSummary(reportdomain.ExtractPlans(snapshotReports))
	if len(parts) > 0 {
		if err = u.summaries.CreateSummaryParts(ctx, slot.ID, parts); err != nil {
			return Prepared{}, err
		}
	}
	prepared.SummaryParts = parts
	return prepared, nil
}

func prepareWithoutReports(slot pubmodels.Slot, settings channelmodels.Schedule) Prepared {
	slot.LeadUserID = nil
	prepared := Prepared{Slot: slot}
	if settings.LeadEnabled && settings.FixedLeadUsername != "" {
		prepared.Lead = &reportmodels.Report{Author: "@" + settings.FixedLeadUsername}
	}
	return prepared
}

func findLeadReport(reports []reportmodels.Report, authorID int64) *reportmodels.Report {
	for i := range reports {
		if reports[i].AuthorID == authorID {
			return &reports[i]
		}
	}
	return nil
}

func previousLead(source *pubmodels.Slot) int64 {
	if source.LeadUserID == nil {
		return 0
	}
	return *source.LeadUserID
}
