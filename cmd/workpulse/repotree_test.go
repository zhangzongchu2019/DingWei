package main

import (
	"context"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/m8"
)

func TestWireRepoTreeDefaultsClosedAndRejectsIncompleteEnablement(t *testing.T) {
	t.Setenv("DW_REPOTREE_ENABLED", "")
	h := &m8.Hub{}
	if err := wireRepoTree(context.Background(), nil, h); err != nil || h.RepoTree != nil || h.RepoTreeGrants != nil {
		t.Fatal("zero configuration did not stay disabled", h, err)
	}
	t.Setenv("DW_REPOTREE_ENABLED", "1")
	if err := wireRepoTree(context.Background(), nil, h); err == nil {
		t.Fatal("incomplete enablement accepted")
	}
	t.Setenv("DW_REPOTREE_ENABLED", "invalid")
	if err := wireRepoTree(context.Background(), nil, h); err == nil {
		t.Fatal("invalid enable flag accepted")
	}
}
