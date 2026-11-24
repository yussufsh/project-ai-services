package openshift

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/project-ai-services/ai-services/assets"
	"github.com/project-ai-services/ai-services/internal/pkg/cli/templates"
	"github.com/project-ai-services/ai-services/internal/pkg/runtime"
	runtimetypes "github.com/project-ai-services/ai-services/internal/pkg/runtime/types"
	"github.com/project-ai-services/ai-services/internal/pkg/vars"
	workertypes "github.com/project-ai-services/ai-services/internal/pkg/worker/types"
)

const testFingerprint = "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"

func TestPrepareValues_PassesGatewayFingerprint(t *testing.T) {
	prev := vars.RuntimeFactory
	vars.RuntimeFactory = runtime.NewRuntimeFactory(runtimetypes.RuntimeTypeOpenShift)
	t.Cleanup(func() { vars.RuntimeFactory = prev })

	tp := templates.NewEmbedTemplateProvider(&assets.WorkerFS, "")

	values, err := prepareValues(tp, workertypes.OpenshiftWorkerOptions{
		WorkerConnectionOptions: workertypes.WorkerConnectionOptions{
			GatewayAddr:        "gateway.example.com:443",
			Token:              "tok",
			GatewayFingerprint: testFingerprint,
		},
	})
	require.NoError(t, err)

	worker, ok := values["worker"].(map[string]interface{})
	require.True(t, ok, "values.worker must be a map")
	assert.Equal(t, testFingerprint, worker["gatewayFingerprint"])
	assert.Equal(t, "tok", worker["token"])
	assert.Equal(t, "gateway.example.com:443", worker["gatewayAddr"])
}

// The worker pod must be started with the fingerprint, otherwise a first
// enrollment would be refused (fail closed) inside the pod.
func TestWorkerTemplates_PassGatewayFingerprintFlag(t *testing.T) {
	for _, path := range []string{
		"worker/openshift/templates/worker.yaml",
		"worker/podman/templates/worker.yaml.tmpl",
	} {
		t.Run(path, func(t *testing.T) {
			data, err := assets.WorkerFS.ReadFile(path)
			require.NoError(t, err)
			assert.Contains(t, string(data), "--gateway-fingerprint={{ .Values.worker.gatewayFingerprint }}")
		})
	}
}
