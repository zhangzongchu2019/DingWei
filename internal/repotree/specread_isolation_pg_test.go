package repotree

import (
	"context"
	"errors"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/specread"
)

type specBindingStub struct{ binding *specread.Binding }

func (s *specBindingStub) SpecReadBinding(context.Context, string, string, string) (*specread.Binding, error) {
	return s.binding, nil
}
func (s *specBindingStub) SetSpecReadBinding(context.Context, string, specread.Binding) error {
	return nil
}
func (s *specBindingStub) DeleteSpecReadBinding(context.Context, string, string, string, string) error {
	return nil
}

type allowSpecProvider struct{}

func (allowSpecProvider) Repository(_ context.Context, id string) (specread.Repository, error) {
	return specread.Repository{ID: id, FullName: "example/" + id}, nil
}
func (allowSpecProvider) Authorize(context.Context, specread.Repository, specread.Binding) error {
	return nil
}
func (allowSpecProvider) Resolve(context.Context, specread.Repository, string) (string, error) {
	return "", specread.ErrUnavailable
}
func (allowSpecProvider) Tree(context.Context, specread.Repository, string) ([]specread.Entry, error) {
	return nil, specread.ErrUnavailable
}
func (allowSpecProvider) Blob(context.Context, specread.Repository, specread.Entry) ([]byte, error) {
	return nil, specread.ErrUnavailable
}
func (allowSpecProvider) Source(specread.Repository, string, string) string { return "" }

func TestPGGrantAndSpecReadBindingDoNotDeriveEachOther(t *testing.T) {
	f := newGrantFixture(t)
	binding := &specread.Binding{Principal: "member", Provider: "github", Instance: "github.com", AccountID: "42", Login: "member"}
	bindings := &specBindingStub{binding: binding}
	legacy := &specread.Service{
		Bindings:     bindings,
		Providers:    map[string]specread.Provider{"github:github.com": allowSpecProvider{}},
		Repositories: map[string]bool{"github:github.com:42": true},
	}
	coordinate := specread.Coordinate{Provider: "github", Instance: "github.com", Repository: "42"}

	// N3: a complete legacy binding and provider authorization do not create
	// even one repo_grants row and therefore cannot derive repository-tree read.
	if _, _, err := legacy.AuthorizeRead(context.Background(), "member", coordinate); err != nil {
		t.Fatal("valid legacy binding fixture denied", err)
	}
	if err := f.authorize(internalActor()); !errors.Is(err, ErrForbidden) {
		t.Fatal("specread binding derived repotree access", err)
	}

	// N2: a real direct repo grant does not replace the independent legacy
	// binding. It remains valid for repotree only.
	if _, err := f.store.Grant(context.Background(), f.admin, f.directGrant(), "grant-n2-n3", f.now); err != nil {
		t.Fatal(err)
	}
	if err := f.authorize(internalActor()); err != nil {
		t.Fatal("direct repo grant denied by repotree", err)
	}
	bindings.binding = nil
	if _, _, err := legacy.AuthorizeRead(context.Background(), "member", coordinate); !errors.Is(err, specread.ErrForbidden) {
		t.Fatal("repo grant replaced legacy binding authorization", err)
	}
}
