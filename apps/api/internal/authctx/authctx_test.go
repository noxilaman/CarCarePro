package authctx

import "testing"

func TestActorCanAccessBranch(t *testing.T) {
	tests := []struct {
		name     string
		actor    Actor
		branchID string
		want     bool
	}{
		{
			name:     "company owner can access any branch",
			actor:    Actor{Role: RoleCompanyOwner},
			branchID: "branch-1",
			want:     true,
		},
		{
			name:     "all branches flag can access any branch",
			actor:    Actor{Role: RoleBranchManager, AllBranches: true},
			branchID: "branch-1",
			want:     true,
		},
		{
			name:     "assigned branch is allowed",
			actor:    Actor{Role: RoleBranchManager, BranchIDs: []string{"branch-1"}},
			branchID: "branch-1",
			want:     true,
		},
		{
			name:     "unassigned branch is denied",
			actor:    Actor{Role: RoleBranchManager, BranchIDs: []string{"branch-2"}},
			branchID: "branch-1",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.actor.CanAccessBranch(tt.branchID); got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}
