// Package httpserver implements Space's generated API contract.
package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/orpheus-agents/orpheus-space/internal/browserauth"
	"github.com/orpheus-agents/orpheus-space/internal/core"
	coreapi "github.com/orpheus-agents/orpheus/client"

	"github.com/orpheus-agents/orpheus-space/internal/api"
	"github.com/orpheus-agents/orpheus-space/internal/config"
	"github.com/orpheus-agents/orpheus-space/internal/schedule"
	"github.com/orpheus-agents/orpheus-space/internal/store"
)

type CoreReader interface {
	store.Catalog
	Run(context.Context, uuid.UUID, uuid.UUID) (coreapi.Run, error)
}
type Server struct {
	auth   *browserauth.Service
	Core   CoreReader
	Store  *store.Store
	Config config.Config
	Now    func() time.Time
}

var _ api.StrictServerInterface = (*Server)(nil)

func value[T any](p *T, fallback T) T {
	if p == nil {
		return fallback
	}
	return *p
}
func response[T any](source any) (T, error) {
	var out T
	raw, err := json.Marshal(source)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(raw, &out)
	return out, err
}

// scheduleView adds deployment-specific links without persisting them in snapshots.
type scheduleView struct {
	schedule.Schedule
	URL     *string `json:"url"`
	CanEdit bool    `json:"can_edit"`
}

func (s *Server) scheduleView(ctx context.Context, task schedule.Schedule) scheduleView {
	view := scheduleView{Schedule: task, CanEdit: task.DeletedAt == nil && principal(ctx).CanManage(task.OwnerEmail)}
	if s.Config.Auth.PublicURL != "" {
		view.URL = new(s.Config.Auth.PublicURL + "/schedules/" + task.ID.String())
	}
	return view
}

func (s *Server) CreateSchedule(ctx context.Context, r api.CreateScheduleRequestObject) (api.CreateScheduleResponseObject, error) {
	if r.Body == nil {
		return nil, schedule.Invalid("body")
	}
	raw, err := json.Marshal(r.Body)
	if err != nil {
		return nil, err
	}
	in := schedule.Defaults()
	if err = json.Unmarshal(raw, &in); err != nil {
		return nil, err
	}
	actor := principal(ctx)
	if !actor.ManageAll && !r.Body.OwnerEmail.IsSpecified() {
		in.OwnerEmail = actor.Email
	}
	out, err := s.Store.Create(ctx, actor, in, r.Params.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	view := s.scheduleView(ctx, out)
	if r.Params.IdempotencyKey != nil {
		// The payload is the original snapshot, but permissions follow the current row.
		current, err := s.Store.Get(ctx, out.ID)
		if err != nil {
			return nil, err
		}
		view.CanEdit = current.DeletedAt == nil && actor.CanManage(current.OwnerEmail)
	}
	return response[api.CreateSchedule201JSONResponse](view)
}
func (s *Server) GetSchedule(ctx context.Context, r api.GetScheduleRequestObject) (api.GetScheduleResponseObject, error) {
	out, err := s.Store.Get(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	return response[api.GetSchedule200JSONResponse](s.scheduleView(ctx, out))
}
func (s *Server) ListSchedules(ctx context.Context, r api.ListSchedulesRequestObject) (api.ListSchedulesResponseObject, error) {
	out, err := s.Store.List(ctx, store.Filter{Owners: value(r.Params.OwnerEmail, []string{}), Unowned: value(r.Params.Unowned, false), Status: string(value(r.Params.Status, ""))}, value(r.Params.Limit, 50), value(r.Params.Cursor, ""))
	if err != nil {
		return nil, err
	}
	items := make([]scheduleView, 0, len(out.Items))
	for _, task := range out.Items {
		items = append(items, s.scheduleView(ctx, task))
	}
	return response[api.ListSchedules200JSONResponse](struct {
		Items      []scheduleView `json:"items"`
		NextCursor *string        `json:"next_cursor"`
	}{items, out.NextCursor})
}
func (s *Server) UpdateSchedule(ctx context.Context, r api.UpdateScheduleRequestObject) (api.UpdateScheduleResponseObject, error) {
	if r.Body == nil {
		return nil, schedule.Invalid("body")
	}
	raw, err := json.Marshal(r.Body)
	if err != nil {
		return nil, err
	}
	out, err := s.Store.Update(ctx, principal(ctx), r.ID, raw)
	if err != nil {
		return nil, err
	}
	return response[api.UpdateSchedule200JSONResponse](s.scheduleView(ctx, out))
}
func (s *Server) DeleteSchedule(ctx context.Context, r api.DeleteScheduleRequestObject) (api.DeleteScheduleResponseObject, error) {
	if err := s.Store.Delete(ctx, principal(ctx), r.ID); err != nil {
		return nil, err
	}
	return api.DeleteSchedule204Response{}, nil
}
func (s *Server) GetSettings(context.Context, api.GetSettingsRequestObject) (api.GetSettingsResponseObject, error) {
	return api.GetSettings200JSONResponse{BrowserAuth: api.SettingsBrowserAuth(s.Config.Auth.Mode), DefaultTemplate: s.Store.DefaultTemplate, DefaultProfile: s.Store.DefaultProfile}, nil
}
func (s *Server) PreviewSchedule(_ context.Context, r api.PreviewScheduleRequestObject) (api.PreviewScheduleResponseObject, error) {
	if r.Body == nil {
		return nil, schedule.Invalid("body")
	}
	after := time.Now()
	if s.Now != nil {
		after = s.Now()
	}
	times := make([]time.Time, 0, 5)
	for range 5 {
		next, err := schedule.Next(r.Body.Cron, r.Body.Timezone, after)
		if err != nil {
			return nil, err
		}
		times = append(times, next)
		after = next
	}
	return api.PreviewSchedule200JSONResponse{Times: times}, nil
}

func (s *Server) ListOccurrences(ctx context.Context, r api.ListOccurrencesRequestObject) (api.ListOccurrencesResponseObject, error) {
	out, err := s.Store.History(ctx, r.ID, value(r.Params.Limit, 50), value(r.Params.Cursor, ""))
	if err != nil {
		return nil, err
	}
	return response[api.ListOccurrences200JSONResponse](out)
}
func (s *Server) GetOccurrence(ctx context.Context, r api.GetOccurrenceRequestObject) (api.GetOccurrenceResponseObject, error) {
	out, err := s.Store.Occurrence(ctx, r.ID, r.OccurrenceID)
	if err != nil {
		return nil, err
	}
	return response[api.GetOccurrence200JSONResponse](out)
}
func (s *Server) RunSchedule(ctx context.Context, r api.RunScheduleRequestObject) (api.RunScheduleResponseObject, error) {
	out, err := s.Store.RunSchedule(ctx, principal(ctx), r.ID, r.Params.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	return response[api.RunSchedule202JSONResponse](out)
}
func (s *Server) ResetSession(ctx context.Context, r api.ResetSessionRequestObject) (api.ResetSessionResponseObject, error) {
	out, err := s.Store.ResetSession(ctx, principal(ctx), r.ID)
	if err != nil {
		return nil, err
	}
	return response[api.ResetSession200JSONResponse](s.scheduleView(ctx, out))
}
func (s *Server) GetOccurrenceResult(ctx context.Context, r api.GetOccurrenceResultRequestObject) (api.GetOccurrenceResultResponseObject, error) {
	occ, err := s.Store.Occurrence(ctx, r.ID, r.OccurrenceID)
	if err != nil {
		return nil, err
	}
	if occ.RunID == nil || occ.SessionID == nil {
		return nil, schedule.Fail(409, "run_not_started", "Run has not been accepted.")
	}
	if s.Core == nil {
		return nil, schedule.Fail(503, "core_unavailable", "Core is temporarily unavailable.")
	}
	run, err := s.Core.Run(ctx, *occ.SessionID, *occ.RunID)
	if err != nil {
		if failure, ok := errors.AsType[*core.Failure](err); ok && failure.Status == 404 {
			return nil, schedule.Fail(404, "run_result_not_found", "Run result is no longer available.")
		}
		return nil, schedule.Fail(503, "core_unavailable", "Core is temporarily unavailable.")
	}
	var message any
	if run.FinalMessage != nil {
		message = map[string]any{"id": run.FinalMessage.ID, "text": run.FinalMessage.Text, "created_at": run.FinalMessage.CreatedAt}
	}
	var problem any
	if run.Error != nil {
		problem = map[string]any{"code": run.Error.Code, "message": run.Error.Message, "phase": run.Error.Phase}
	}
	return response[api.GetOccurrenceResult200JSONResponse](map[string]any{"run_status": run.Status, "fetched_at": time.Now().UTC(), "final_message": message, "error": problem})
}

func (s *Server) GetProfiles(ctx context.Context, r api.GetProfilesRequestObject) (api.GetProfilesResponseObject, error) {
	if err := validateCatalogNames(r.Params.Name, r.Params.NameContains); err != nil {
		return nil, err
	}
	if s.Core == nil {
		return nil, schedule.Fail(503, "core_unavailable", "Orpheus is temporarily unavailable.")
	}
	profiles, err := s.Core.Profiles(ctx, &coreapi.GetProfilesParams{Active: r.Params.Active, Available: r.Params.Available, Name: r.Params.Name, NameContains: r.Params.NameContains, Limit: r.Params.Limit, Cursor: r.Params.Cursor})
	if err != nil {
		if failure, ok := errors.AsType[*core.Failure](err); ok && failure.Status == 422 && (failure.Code == "invalid_cursor" || failure.Code == "validation_error") {
			problem := schedule.Fail(422, failure.Code, "Invalid profile catalog query.")
			problem.Problem.Details = failure.Details
			return nil, problem
		}
		return nil, schedule.Fail(503, "core_unavailable", "Orpheus is temporarily unavailable.")
	}
	type item struct {
		coreapi.Profile
		IsDefault bool `json:"is_default"`
	}
	items := make([]item, 0, len(profiles.Items))
	for _, p := range profiles.Items {
		items = append(items, item{p, p.Name == s.Store.DefaultProfile})
	}
	return response[api.GetProfiles200JSONResponse](struct {
		Items      []item  `json:"items"`
		NextCursor *string `json:"next_cursor"`
		PrevCursor *string `json:"prev_cursor"`
	}{items, profiles.NextCursor, profiles.PrevCursor})
}
func (s *Server) GetTemplates(ctx context.Context, r api.GetTemplatesRequestObject) (api.GetTemplatesResponseObject, error) {
	if err := validateCatalogNames(r.Params.Name, r.Params.NameContains); err != nil {
		return nil, err
	}
	if s.Core == nil {
		return nil, schedule.Fail(503, "core_unavailable", "Orpheus is temporarily unavailable.")
	}
	templates, err := s.Core.Templates(ctx, &coreapi.GetTemplatesParams{Harness: r.Params.Harness, Active: r.Params.Active, Name: r.Params.Name, NameContains: r.Params.NameContains, Limit: r.Params.Limit, Cursor: r.Params.Cursor})
	if err != nil {
		if failure, ok := errors.AsType[*core.Failure](err); ok && failure.Status == 422 && (failure.Code == "invalid_cursor" || failure.Code == "validation_error") {
			problem := schedule.Fail(422, failure.Code, "Invalid template catalog query.")
			problem.Problem.Details = failure.Details
			return nil, problem
		}
		return nil, schedule.Fail(503, "core_unavailable", "Orpheus is temporarily unavailable.")
	}
	type item struct {
		coreapi.Template
		IsDefault bool `json:"is_default"`
	}
	items := make([]item, 0, len(templates.Items))
	for _, t := range templates.Items {
		items = append(items, item{t, t.Name == s.Store.DefaultTemplate})
	}
	return response[api.GetTemplates200JSONResponse](struct {
		Items      []item  `json:"items"`
		NextCursor *string `json:"next_cursor"`
		PrevCursor *string `json:"prev_cursor"`
	}{items, templates.NextCursor, templates.PrevCursor})
}

func (s *Server) GetServices(ctx context.Context, r api.GetServicesRequestObject) (api.GetServicesResponseObject, error) {
	if s.Core == nil {
		return nil, schedule.Fail(503, "core_unavailable", "Orpheus is temporarily unavailable.")
	}
	p := r.Params
	if p.Search != nil && (p.Code != nil || strings.TrimSpace(*p.Search) == "" || strings.ContainsRune(*p.Search, 0) || !utf8.ValidString(*p.Search)) {
		return nil, schedule.InvalidAt("query", "search")
	}
	services, err := s.Core.Services(ctx, &coreapi.GetServicesParams{Code: p.Code, Search: p.Search, Cursor: p.Cursor, Limit: p.Limit})
	if err != nil {
		if failure, ok := errors.AsType[*core.Failure](err); ok && failure.Status == 422 && (failure.Code == "invalid_cursor" || failure.Code == "validation_error") {
			problem := schedule.Fail(422, failure.Code, "Invalid service catalog query.")
			problem.Problem.Details = failure.Details
			return nil, problem
		}
		return nil, schedule.Fail(503, "core_unavailable", "Orpheus is temporarily unavailable.")
	}
	items := make([]api.Service, 0, len(services.Items))
	for _, service := range services.Items {
		items = append(items, api.Service{
			ID: service.ID, Code: service.Code, Name: service.Name,
			Description: service.Description, EnvNames: service.EnvNames,
		})
	}
	return response[api.GetServices200JSONResponse](struct {
		Items      []api.Service `json:"items"`
		NextCursor *string       `json:"next_cursor"`
		PrevCursor *string       `json:"prev_cursor"`
	}{items, services.NextCursor, services.PrevCursor})
}
