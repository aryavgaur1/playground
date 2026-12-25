package mocks

import (
	"fmt"

	"github.com/kyverno/kyverno/pkg/globalcontext/store"

	"github.com/kyverno/playground/backend/pkg/engine/models"
)

type globalContextEntry models.GlobalContextEntry

func (e globalContextEntry) Get(projection string) (any, error) {
	if projection == "" {
		return e.Value, nil
	}
	value, ok := e.Projections[projection]
	if !ok {
		return nil, fmt.Errorf("global context projection %q is missing", projection)
	}
	return value, nil
}

func (e globalContextEntry) Stop() {}

func GlobalContextStore(entries map[string]models.GlobalContextEntry) (store.Store, error) {
	result := store.New(0)
	for name, entry := range entries {
		if err := result.Set(name, globalContextEntry(entry)); err != nil {
			return nil, err
		}
	}
	return result, nil
}
