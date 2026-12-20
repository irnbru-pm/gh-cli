//go:build darwin

package keyring

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVaultKey(t *testing.T) {
	require.Equal(t, "GH_TOKEN_GITHUB_COM", vaultKey("gh:github.com", ""))
	require.Equal(t, "GH_TOKEN_GITHUB_COM_MONA_LISA", vaultKey("gh:github.com", "mona-lisa"))
	require.Equal(t, "GH_TOKEN_GHE_EXAMPLE_COM_OCTO_CAT", vaultKey("gh:ghe.example.com", "octo_cat"))
}

func TestTokenRequestDetail(t *testing.T) {
	require.Equal(t, "gh needs the active GitHub token for github.com", tokenRequestDetail("gh:github.com", ""))
	require.Equal(t, "gh needs the GitHub token for github.com account monalisa", tokenRequestDetail("gh:github.com", "monalisa"))
}

func TestApprovalEventNotice(t *testing.T) {
	require.Equal(t, "irnbru: human approval requested, waiting for response…\n", approvalEventNotice("human-approval-required"))
	require.Empty(t, approvalEventNotice("other-event"))
}

func TestApprovalDecisionNotice(t *testing.T) {
	require.Equal(t, "irnbru: approved\n", approvalDecisionNotice("approved"))
	require.Equal(t, "irnbru: denied\n", approvalDecisionNotice("denied"))
	require.Empty(t, approvalDecisionNotice("other-decision"))
}

func TestApprovalServiceUnavailableMessage(t *testing.T) {
	require.Equal(t,
		"IrnBru approval service is blocked by this process's sandbox; retry with elevated permissions",
		approvalServiceUnavailableMessage(true))
	require.Equal(t,
		"IrnBru approval service is not running; open the menu bar app",
		approvalServiceUnavailableMessage(false))
}

func TestAV5ServiceIsolation(t *testing.T) {
	require.Equal(t, "dev.mxcl.irnbru.approval", approvalService)
	require.NotContains(t, approvalService, "av2")
}
