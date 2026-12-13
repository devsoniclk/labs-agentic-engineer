// Copyright (c) 2026, WSO2 LLC. (https://www.wso2.com).
//
// WSO2 LLC. licenses this file to you under the Apache License,
// Version 2.0 (the "License"); you may not use this file except
// in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package cmd

import (
	"io"
	"path/filepath"
	"testing"
)

// Local-only commands used to fail before running, because the persistent
// pre-run hook connected to the cluster for every command except bare `aectl`.
func TestLocalOnlyCommandsDoNotNeedACluster(t *testing.T) {
	rootCmd.InitDefaultHelpCmd()
	rootCmd.InitDefaultCompletionCmd()

	for _, args := range [][]string{{"help"}, {"completion"}, {"completion", "bash"}, {"completion", "zsh"}} {
		cmd, _, err := rootCmd.Find(args)
		if err != nil {
			t.Fatalf("Find(%v): %v", args, err)
		}
		if needsCluster(cmd) {
			t.Errorf("needsCluster(%v) = true; want false", args)
		}
	}
}

// The completion scripts call the hidden `__complete` command on every tab press, so it has to run without a kubeconfig
// too: `needsCluster` skips it by name, and this pins that down against the real command tree rather than the name list.
func TestCompletionRequestRunsWithoutAKubeconfig(t *testing.T) {
	oldKubeconfig := kubeconfig
	kubeconfig = filepath.Join(t.TempDir(), "missing-kubeconfig")
	t.Cleanup(func() { kubeconfig = oldKubeconfig })

	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)
	rootCmd.SetArgs([]string{"__complete", "platform", ""})
	t.Cleanup(func() { rootCmd.SetArgs(nil) })

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("aectl __complete platform with no kubeconfig: %v", err)
	}
}

func TestClusterCommandsStillNeedACluster(t *testing.T) {
	for _, args := range [][]string{{"platform", "status"}, {"platform", "install"}, {"platform", "config", "export"}} {
		cmd, _, err := rootCmd.Find(args)
		if err != nil {
			t.Fatalf("Find(%v): %v", args, err)
		}
		if !needsCluster(cmd) {
			t.Errorf("needsCluster(%v) = false; want true", args)
		}
	}
}

func TestConfigTestWithAFileDoesNotNeedACluster(t *testing.T) {
	cmd, _, err := rootCmd.Find([]string{"platform", "config", "test"})
	if err != nil {
		t.Fatalf("Find: %v", err)
	}

	oldFile := configTestFile
	t.Cleanup(func() { configTestFile = oldFile })

	configTestFile = ""
	if !needsCluster(cmd) {
		t.Error("needsCluster(platform config test) = false; with no --config it reads the cluster ConfigMap")
	}

	configTestFile = "local-config.yaml"
	if needsCluster(cmd) {
		t.Error("needsCluster(platform config test --config file) = true; a local file is validated without the cluster")
	}
}

func TestCompletionRunsWithoutAKubeconfig(t *testing.T) {
	oldKubeconfig := kubeconfig
	kubeconfig = filepath.Join(t.TempDir(), "missing-kubeconfig")
	t.Cleanup(func() { kubeconfig = oldKubeconfig })

	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)
	rootCmd.SetArgs([]string{"completion", "bash"})
	t.Cleanup(func() { rootCmd.SetArgs(nil) })

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("aectl completion bash with no kubeconfig: %v", err)
	}
}
