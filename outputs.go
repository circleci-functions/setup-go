package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"
)

// outputs are the values setup-go hands to later steps in the job, read with
// ${{ steps.<id>.outputs.<name> }}.
var outputs = []functionyaml.Output{
	{Name: "version", Type: "string", Description: "The exact Go version that was installed or used, such as 1.24.3, without the go prefix."},
	{Name: "path", Type: "string", Description: "The toolchain's root directory (GOROOT)."},
}

// setOutputs sets the outputs for the toolchain that was set up, given its
// GOROOT and the version it reports. A run outside a job is not an error.
func setOutputs(ctx context.Context, client *sdk.Client, gorootDir, goVersion string) error {
	if version := shortVersion(goVersion); version != "" {
		if err := setOutput(ctx, client, "version", version); err != nil {
			return err
		}
	}
	if gorootDir != "" {
		if err := setOutput(ctx, client, "path", gorootDir); err != nil {
			return err
		}
	}
	return nil
}

// shortVersion turns the version a toolchain reports, such as "go1.24.3" or
// "go1.24.3 X:nocoverageredesign", into "1.24.3".
func shortVersion(goVersion string) string {
	fields := strings.Fields(goVersion)
	if len(fields) == 0 {
		return ""
	}
	return strings.TrimPrefix(fields[0], "go")
}

func setOutput(ctx context.Context, client *sdk.Client, name string, value any) error {
	err := client.SetOutput(ctx, name, value)
	if err != nil && !errors.Is(err, sdk.ErrNoServer) && !errors.Is(err, sdk.ErrOutputsUnavailable) {
		return fmt.Errorf("set output %s: %w", name, err)
	}
	return nil
}
