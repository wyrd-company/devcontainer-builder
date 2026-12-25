// relationships:
//
//	references: [stage, ../features/publish, ../registryauth/collections]
package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/wyrd-company/devcontainer-builder/pkg/features"
	"github.com/wyrd-company/devcontainer-builder/pkg/oci"
	"github.com/wyrd-company/devcontainer-builder/pkg/registryauth"
)

func (a *application) featuresPublishCommand() *cobra.Command {
	var opts features.PublishOptions
	cmd := &cobra.Command{
		Use: "publish <target>", Short: "Package and publish local Features to an OCI registry",
		Long: "Package a Feature folder or a folder of Features and publish them to <registry>/<namespace>/<id>.\nVersions that the registry already has are skipped. Progress goes to stderr; stdout has one JSON object keyed by Feature ID.",
		Args: cobra.ExactArgs(1),
	}
	cmd.Flags().StringVarP(&opts.Registry, "registry", "r", "ghcr.io", "OCI registry name")
	cmd.Flags().StringVarP(&opts.Namespace, "namespace", "n", "", "Collection namespace, such as <owner>/<repo> (required)")
	_ = cmd.MarkFlagRequired("namespace")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if opts.Registry == "" {
			return usageError("--registry must not be empty")
		}
		a.exportStdout = true
		opts.Target, opts.Logger = args[0], a.logf
		client := oci.NewClient().WithAuth(registryauth.Collections{Store: registryauth.FromEnvironment()})
		result, err := features.Publish(cmd.Context(), client, opts)
		if err != nil {
			return err
		}
		// Written as upstream spells it: json.Encoder would escape "<" and "&".
		data, err := result.MarshalJSON()
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(a.stdout, string(data)); err != nil {
			a.outputErr = err
			return err
		}
		return nil
	}
	return cmd
}
