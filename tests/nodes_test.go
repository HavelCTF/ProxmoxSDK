// SPDX-License-Identifier: MIT
// Copyright (c) 2026 HavelCTF

package tests

import (
	"fmt"
	"testing"

	"github.com/HavelCTF/ProxmoxSDK/pkg/proxmox"
	"github.com/HavelCTF/ProxmoxSDK/tests/mocks"
	"github.com/h2non/gock"
	"github.com/stretchr/testify/assert"
)

func TestNodeService(t *testing.T) {
	client := proxmox.NewClient(testURI, testToken, testUUID)
	nodeService := client.Node("testnode")

	assert.Equal(t, "testnode", nodeService.Node())
}

func TestGetNodesInvalidJSON(t *testing.T) {
	defer gock.Off()
	mockClient := initTestClient()
	mocks.NodesInvalidJSON(mockClient.BaseURL())

	_, err := mockClient.GetNodes()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "/nodes")
	assert.NotContains(t, err.Error(), "version")
	assert.True(t, gock.IsDone())
}

func TestGetNodes(t *testing.T) {
	defer gock.Off()
	mockClient := initTestClient()
	mocks.Nodes(mockClient.BaseURL())

	nodes, err := mockClient.GetNodes()
	assert.NoError(t, err)

	for idx, node := range nodes.Data {
		assert.Equal(t, fmt.Sprintf("node%d", idx+1), node.Node)
	}
	assert.True(t, gock.IsDone())
}
