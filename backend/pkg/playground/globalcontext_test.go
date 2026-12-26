package playground_test

import (
	"context"
	"strings"
	"testing"

	"github.com/kyverno/kyverno/pkg/engine/api"
	"github.com/stretchr/testify/require"

	"github.com/kyverno/playground/backend/pkg/cluster"
	"github.com/kyverno/playground/backend/pkg/crd"
	"github.com/kyverno/playground/backend/pkg/engine/models"
	"github.com/kyverno/playground/backend/pkg/playground"
)

const globalContextParameters = `
globalContext:
  settings:
    value:
      environment: production
    projections:
      environment: production
`

const globalContextPod = `
apiVersion: v1
kind: Pod
metadata:
  name: global-context-test
  labels:
    environment: production
spec:
  containers:
  - name: nginx
    image: nginx:1.27
`

func TestGlobalContextFixtures(t *testing.T) {
	tests := []struct {
		name               string
		policy             string
		resource           string
		missingEntryStatus api.RuleStatus
	}{
		{
			name:               "Kubernetes ValidatingPolicy",
			missingEntryStatus: api.RuleStatusFail,
			resource:           globalContextPod,
			policy: `
apiVersion: policies.kyverno.io/v1beta1
kind: ValidatingPolicy
metadata:
  name: check-environment
spec:
  validationActions: [Deny]
  matchConstraints:
    resourceRules:
    - apiGroups: [""]
      apiVersions: ["v1"]
      operations: ["CREATE"]
      resources: ["pods"]
  validations:
  - expression: >-
      globalContext.get("settings", "environment") == object.metadata.labels.environment &&
      globalContext.get("settings", "").environment == object.metadata.labels.environment
    message: Environment must match the fixture.
`,
		},
		{
			name:               "JSON ValidatingPolicy",
			missingEntryStatus: api.RuleStatusFail,
			resource:           `{"environment":"production"}`,
			policy: `
apiVersion: policies.kyverno.io/v1beta1
kind: ValidatingPolicy
metadata:
  name: check-environment
spec:
  evaluation:
    mode: JSON
  validations:
  - expression: globalContext.get("settings", "environment") == object.environment
    message: Environment must match the fixture.
`,
		},
		{
			name:               "legacy ClusterPolicy",
			missingEntryStatus: api.RuleStatusError,
			resource:           globalContextPod,
			policy: `
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: check-environment
spec:
  background: false
  rules:
  - name: use-global-context
    match:
      any:
      - resources:
          kinds: [Pod]
    context:
    - name: expectedEnvironment
      globalReference:
        name: settings.environment
    validate:
      message: Environment must match the fixture.
      pattern:
        metadata:
          labels:
            environment: "{{ expectedEnvironment }}"
`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cl := cluster.NewFake()
			for _, scenario := range []struct {
				name    string
				context string
				status  api.RuleStatus
			}{
				{name: "matching fixture", context: globalContextParameters, status: api.RuleStatusPass},
				{name: "different fixture", context: strings.ReplaceAll(globalContextParameters, "production", "staging"), status: api.RuleStatusFail},
				{name: "missing projection", context: "globalContext:\n  settings:\n    value:\n      environment: production", status: api.RuleStatusError},
				{name: "missing entry", context: "globalContext: {}", status: test.missingEntryStatus},
				{name: "matching fixture after errors", context: globalContextParameters, status: api.RuleStatusPass},
			} {
				t.Run(scenario.name, func(t *testing.T) {
					response, err := playground.Run(context.Background(), cl, &playground.EngineRequest{
						Policies:  test.policy,
						Resources: test.resource,
						Context:   scenario.context,
					}, crd.APIConfiguration{})
					require.NoError(t, err)
					var rules []models.RuleResponse
					for _, evaluation := range response.Validation {
						rules = append(rules, evaluation.PolicyResponse.Rules...)
					}
					require.Len(t, rules, 1)
					result := rules[0]
					require.Equal(t, scenario.status, result.Status, result.Message)
				})
			}
		})
	}
}
