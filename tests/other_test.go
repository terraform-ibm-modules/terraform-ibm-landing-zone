// Tests in this file are NOT run in the PR pipeline. They are run in the continuous testing pipeline along with the ones in pr_test.go
package test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/terraform-ibm-modules/ibmcloud-terratest-wrapper/testhelper"
	"github.com/terraform-ibm-modules/ibmcloud-terratest-wrapper/testschematic"
)

func TestRunROKSQuickStartPatternSchematics(t *testing.T) {
	t.Parallel()

	options := setupOptionsSchematics(t, "rqs-sc", roksQuickstartPatternTerraformDir)

	options.TerraformVars = []testschematic.TestSchematicTerraformVar{
		{Name: "ibmcloud_api_key", Value: options.RequiredEnvironmentVars["TF_VAR_ibmcloud_api_key"], DataType: "string", Secure: true},
		{Name: "region", Value: options.Region, DataType: "string"},
		{Name: "prefix", Value: options.Prefix, DataType: "string"},
		{Name: "entitlement", Value: "cloud_pak", DataType: "string"},
	}

	err := options.RunSchematicTest()
	assert.NoError(t, err, "Schematic Test had unexpected error")
}

func TestRunVSIPatternSchematics(t *testing.T) {
	t.Parallel()

	options := setupOptionsSchematics(t, "vsi-sc", vsiPatternTerraformDir)

	options.TerraformVars = []testschematic.TestSchematicTerraformVar{
		{Name: "ibmcloud_api_key", Value: options.RequiredEnvironmentVars["TF_VAR_ibmcloud_api_key"], DataType: "string", Secure: true},
		{Name: "region", Value: options.Region, DataType: "string"},
		{Name: "prefix", Value: options.Prefix, DataType: "string"},
		{Name: "ssh_public_key", Value: sshPublicKey(t), DataType: "string"},
		{Name: "add_atracker_route", Value: add_atracker_route, DataType: "bool"},
		{Name: "enable_transit_gateway", Value: false, DataType: "bool"},
		{Name: "user_data", Value: user_data, DataType: "map(object({ user_data = string }))"},
	}

	err := options.RunSchematicTest()
	assert.NoError(t, err, "Schematic Test had unexpected error")
}

func TestRunRoksPatternSchematics(t *testing.T) {
	t.Parallel()

	options := setupOptionsSchematics(t, "ocp-sc", roksPatternTerraformDir)

	options.TerraformVars = []testschematic.TestSchematicTerraformVar{
		{Name: "ibmcloud_api_key", Value: options.RequiredEnvironmentVars["TF_VAR_ibmcloud_api_key"], DataType: "string", Secure: true},
		{Name: "region", Value: options.Region, DataType: "string"},
		{Name: "prefix", Value: options.Prefix, DataType: "string"},
		{Name: "tags", Value: options.Tags, DataType: "list(string)"},
		{Name: "entitlement", Value: "cloud_pak", DataType: "string"},
		{Name: "flavor", Value: "bx2.4x16", DataType: "string"},
		{Name: "enable_transit_gateway", Value: false, DataType: "bool"},
	}

	err := options.RunSchematicTest()
	assert.NoError(t, err, "Schematic Test had unexpected error")
}

func TestRunOverrideExample(t *testing.T) {
	t.Parallel()

	sshPublicKey := sshPublicKey(t)

	overrideJsonString, err := os.ReadFile("resources/override-example.json")
	require.NoError(t, err, "Failed to read override example JSON")

	options := testhelper.TestOptionsDefaultWithVars(&testhelper.TestOptions{
		Testing:      t,
		TerraformDir: overrideExampleTerraformDir,
		Prefix:       "slz-ex",
		TerraformVars: map[string]interface{}{
			"ssh_key":              sshPublicKey,
			"override_json_string": string(overrideJsonString),
			"kms_endpoint_type":    "public",
		},
		CloudInfoService: sharedInfoSvc,
	})

	output, err := options.RunTestConsistency()
	assert.Nil(t, err, "This should not have errored")
	assert.NotNil(t, output, "Expected some output")
}

// TestRunVSIPatternWithHPCS is the single HPCS test for this module. Only one HPCS test is kept because every HPCS
// test shares the same permanent HPCS instance and its service to service auth policies, and running more than one
// caused them to clash and fail.
// NOTE: This test may fail if the account already has an existing HPCS auth policy.
func TestRunVSIPatternWithHPCS(t *testing.T) {
	t.Parallel()

	options := setupOptionsVsiPattern(t, "vsi-hp")

	options.TerraformVars["hs_crypto_instance_name"] = permanentResources["hpcs_name_south"]
	options.TerraformVars["hs_crypto_resource_group"] = permanentResources["hpcs_rg_south"]
	options.TerraformVars["skip_kms_block_storage_s2s_auth_policy"] = true
	options.TerraformVars["provider_visibility"] = "public"
	// If "jp-osa" was the best region selected, default to us-south instead.
	// "jp-osa" is currently not allowing hs-crypto be used for encrypting buckets in that region.
	currentRegion, ok := options.TerraformVars["region"]
	if ok && currentRegion == "jp-osa" {
		options.TerraformVars["region"] = "us-south"
	}

	output, err := options.RunTestConsistency()
	assert.Nil(t, err, "This should not have errored")
	assert.NotNil(t, output, "Expected some output")
}
