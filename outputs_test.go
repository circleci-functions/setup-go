package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"
	"github.com/circleci-functions/toolkit/sdk/sdktest"
)

func TestSetOutputs(t *testing.T) {
	cases := []struct {
		name      string
		goroot    string
		goVersion string
		want      map[string]any
	}{
		{
			name:      "release",
			goroot:    "/home/circleci/.cache/setup-go/go1.24.3",
			goVersion: "go1.24.3",
			want:      map[string]any{"version": "1.24.3", "path": "/home/circleci/.cache/setup-go/go1.24.3"},
		},
		{
			name:      "experiment suffix",
			goroot:    "/usr/local/go",
			goVersion: "go1.26.0 X:nocoverageredesign",
			want:      map[string]any{"version": "1.26.0", "path": "/usr/local/go"},
		},
		{
			name:      "prerelease",
			goroot:    "/usr/local/go",
			goVersion: "go1.25rc1",
			want:      map[string]any{"version": "1.25rc1", "path": "/usr/local/go"},
		},
		{
			name:   "version unknown",
			goroot: "/usr/local/go",
			want:   map[string]any{"path": "/usr/local/go"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := sdktest.NewServer(t)
			assert.NilError(t, setOutputs(context.Background(), srv.Client(), tc.goroot, tc.goVersion))
			assert.Check(t, cmp.DeepEqual(srv.Outputs(), tc.want))
		})
	}
}

func TestOutputsAreValid(t *testing.T) {
	err := functionyaml.Validate(functionyaml.Descriptor{Name: "setup-go", Outputs: outputs})
	assert.NilError(t, err)
}

func TestSetOutputs_ServerRefusal(t *testing.T) {
	cases := []struct {
		name    string
		message string
		wantErr string
	}{
		{name: "step cannot set outputs", message: "this step cannot set outputs"},
		{name: "undeclared output", message: "'version' is not an output of setup-go", wantErr: "set output version"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"` + tc.message + `"}`))
			}))
			t.Cleanup(srv.Close)

			err := setOutputs(context.Background(), sdk.NewWithBaseURL(srv.URL), "/usr/local/go", "go1.24.3")
			if tc.wantErr == "" {
				assert.NilError(t, err)
				return
			}
			assert.ErrorContains(t, err, tc.wantErr)
		})
	}
}

func TestSetOutput_OutputsUnavailable(t *testing.T) {
	srv := sdktest.NewServer(t)
	srv.RefuseOutputs()

	err := setOutput(context.Background(), srv.Client(), outputs[0].Name, "value")
	assert.NilError(t, err)
	assert.Check(t, cmp.Len(srv.Outputs(), 0))
}
