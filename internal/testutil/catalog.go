//go:build integration || live

package testutil

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/orpheus-agents/orpheus-space/internal/config"
	coreapi "github.com/orpheus-agents/orpheus/client"
)

type Catalog struct{}

func (Catalog) Profiles(_ context.Context, params *coreapi.GetProfilesParams) (coreapi.Profiles, error) {
	items := []coreapi.Profile{}
	for _, name := range []string{"default", "other"} {
		if params != nil && (params.Name != nil && *params.Name != name || params.Active != nil && !*params.Active || params.Available != nil && !*params.Available) {
			continue
		}
		items = append(items, coreapi.Profile{ID: uuid.NewSHA1(uuid.NameSpaceURL, []byte(name)), Name: name, Harness: coreapi.ProfileHarnessCodex, Model: "gpt-test", AccountID: uuid.NewSHA1(uuid.NameSpaceURL, []byte("account")), AccountName: "Account", Active: true, AccountActive: true, Available: true})
	}
	return coreapi.Profiles{Items: items}, nil
}
func (Catalog) Templates(_ context.Context, params *coreapi.GetTemplatesParams) (coreapi.Templates, error) {
	items := []coreapi.Template{}
	for _, name := range []string{"sandbox", "other"} {
		if params != nil && params.Name != nil && *params.Name != name {
			continue
		}
		if params != nil && params.Active != nil && !*params.Active {
			continue
		}
		if params != nil && params.Harness != nil && *params.Harness != "codex" {
			continue
		}
		items = append(items, coreapi.Template{Harnesses: []string{"codex"}, ID: uuid.NewSHA1(uuid.NameSpaceURL, []byte(name)), Name: name, TemplateName: name, Active: true})
	}
	return coreapi.Templates{Items: items}, nil
}
func (Catalog) Run(context.Context, uuid.UUID, uuid.UUID) (coreapi.Run, error) {
	return coreapi.Run{}, errors.New("unexpected run request")
}
func Execution() config.Execution {
	var c config.Execution
	c.Agent.Profile = "default"
	c.Sandbox.Template = "sandbox"
	return c
}

func (Catalog) Services(context.Context, *coreapi.GetServicesParams) (coreapi.Services, error) {
	return coreapi.Services{Items: []coreapi.Service{
		{ID: uuid.NewSHA1(uuid.NameSpaceURL, []byte("service/a")), Delivery: coreapi.ServiceDeliveryDirect, Code: "a", Name: "Service A", Description: "First test service", EnvNames: []string{"A"}},
		{ID: uuid.NewSHA1(uuid.NameSpaceURL, []byte("service/b")), Delivery: coreapi.ServiceDeliveryDirect, Code: "b", Name: "Service B", Description: "Second test service", EnvNames: []string{"B"}},
		{ID: uuid.NewSHA1(uuid.NameSpaceURL, []byte("service/orpheus-space")), Delivery: coreapi.ServiceDeliveryDirect, Code: "orpheus-space", Name: "Orpheus Space", Description: "Manage schedules", EnvNames: []string{"ORPHEUS_SPACE_API_KEY"}},
		{ID: uuid.NewSHA1(uuid.NameSpaceURL, []byte("service/gitlab-registry")), Delivery: coreapi.ServiceDeliveryDirect, Code: "gitlab-registry", Name: "GitLab Registry", Description: "Pull images", EnvNames: []string{"GITLAB_REGISTRY_TOKEN"}},
	}}, nil
}
