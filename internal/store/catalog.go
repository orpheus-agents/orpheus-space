package store

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/orpheus-agents/orpheus-space/internal/schedule"
	coreapi "github.com/orpheus-agents/orpheus/client"
)

type Catalog interface {
	Profiles(context.Context, *coreapi.GetProfilesParams) (coreapi.Profiles, error)
	Templates(context.Context, *coreapi.GetTemplatesParams) (coreapi.Templates, error)
	Services(context.Context, *coreapi.GetServicesParams) (coreapi.Services, error)
}

// A pure pause skips both catalog lookups.
func (s *Store) validateSelection(ctx context.Context, profile, template string, services []string) error {
	if strings.ContainsRune(profile, 0) || !utf8.ValidString(profile) {
		return schedule.Invalid("profile")
	}
	if strings.ContainsRune(template, 0) || !utf8.ValidString(template) {
		return schedule.Invalid("template")
	}
	if profile == "" && template == "" && len(services) == 0 {
		return nil
	}
	unavailable := schedule.Fail(503, "core_unavailable", "Orpheus is temporarily unavailable.")
	if s.Catalog == nil {
		return unavailable
	}
	var harness coreapi.ProfileHarness
	if profile != "" {
		profiles, err := s.Catalog.Profiles(ctx, &coreapi.GetProfilesParams{Name: &profile})
		if err != nil {
			return unavailable
		}
		index := slices.IndexFunc(profiles.Items, func(p coreapi.Profile) bool { return p.Name == profile })
		if index < 0 {
			return invalidProfile("profile_not_found", "The selected profile is not registered.")
		}
		selected := profiles.Items[index]
		if !selected.Active {
			return invalidProfile("profile_inactive", "Choose an active profile to save the schedule.")
		}
		if !selected.AccountActive {
			return invalidProfile("account_inactive", "The selected profile's account is inactive.")
		}
		harness = selected.Harness
	}
	if template != "" {
		templates, err := s.Catalog.Templates(ctx, &coreapi.GetTemplatesParams{Name: &template})
		if err != nil {
			return unavailable
		}
		index := slices.IndexFunc(templates.Items, func(t coreapi.Template) bool { return t.Name == template })
		if index < 0 {
			return invalidTemplate("template_not_found", "The selected template is not registered.")
		}
		selected := templates.Items[index]
		if !selected.Active {
			return invalidTemplate("template_inactive", "Choose an active template to save the schedule.")
		}
		if !slices.Contains(selected.Harnesses, string(harness)) {
			return invalidTemplate("incompatible_harness", "Choose a template that supports the profile's harness.")
		}
	}
	for batch := range slices.Chunk(services, 50) {
		catalog, err := s.Catalog.Services(ctx, &coreapi.GetServicesParams{Code: &batch, Limit: new(50)})
		if err != nil {
			return unavailable
		}
		for _, code := range batch {
			if !slices.ContainsFunc(catalog.Items, func(service coreapi.Service) bool { return service.Code == code }) {
				return schedule.Invalid("services")
			}
		}
	}
	return nil
}

func invalidTemplate(code, message string) error {
	err := schedule.Invalid("template")
	err.Problem.Message = message
	err.Problem.Details[0].Code = code
	return err
}

func invalidProfile(code, message string) error {
	err := schedule.Invalid("profile")
	err.Problem.Message = message
	err.Problem.Details[0].Code = code
	return err
}
