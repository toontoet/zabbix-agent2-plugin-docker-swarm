package main

import "testing"

func TestCountEligibleNodes_GlobalManagerConstraint(t *testing.T) {
	nodes := []Node{
		{
			ID: "node-1",
			Spec: NodeSpec{
				Role:         "manager",
				Availability: "active",
			},
		},
		{
			ID: "node-2",
			Spec: NodeSpec{
				Role:         "worker",
				Availability: "active",
			},
		},
		{
			ID: "node-3",
			Spec: NodeSpec{
				Role:         "worker",
				Availability: "active",
			},
		},
		{
			ID: "node-4",
			Spec: NodeSpec{
				Role:         "manager",
				Availability: "active",
			},
		},
	}

	count, err := countEligibleNodes(nodes, []string{"node.role == manager"})
	if err != nil {
		t.Fatalf("countEligibleNodes returned error: %v", err)
	}

	if count != 2 {
		t.Fatalf("expected 2 eligible nodes, got %d", count)
	}
}

func TestCountEligibleNodes_GlobalLabelConstraints(t *testing.T) {
	nodes := []Node{
		{
			ID: "worker-1",
			Spec: NodeSpec{
				Role:         "worker",
				Availability: "active",
				Labels: map[string]string{
					"silver": "true",
					"gold":   "true",
				},
			},
		},
		{
			ID: "worker-2",
			Spec: NodeSpec{
				Role:         "worker",
				Availability: "active",
				Labels: map[string]string{
					"silver": "true",
					"gold":   "false",
				},
			},
		},
		{
			ID: "manager-1",
			Spec: NodeSpec{
				Role:         "manager",
				Availability: "active",
				Labels: map[string]string{
					"silver": "false",
					"gold":   "false",
				},
			},
		},
	}

	constraints := []string{
		"node.role == worker",
		"node.labels.silver == true",
		"node.labels.gold == true",
	}

	count, err := countEligibleNodes(nodes, constraints)
	if err != nil {
		t.Fatalf("countEligibleNodes returned error: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected 1 eligible node, got %d", count)
	}
}

func TestCountEligibleNodes_SkipsDrainedNodes(t *testing.T) {
	nodes := []Node{
		{
			ID: "worker-active",
			Spec: NodeSpec{
				Role:         "worker",
				Availability: "active",
				Labels: map[string]string{
					"silver": "true",
				},
			},
		},
		{
			ID: "worker-drain",
			Spec: NodeSpec{
				Role:         "worker",
				Availability: "drain",
				Labels: map[string]string{
					"silver": "true",
				},
			},
		},
	}

	count, err := countEligibleNodes(nodes, []string{"node.labels.silver == true"})
	if err != nil {
		t.Fatalf("countEligibleNodes returned error: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected 1 eligible node, got %d", count)
	}
}

func TestCountEligibleNodes_NotEqualMatchesMissingLabel(t *testing.T) {
	nodes := []Node{
		{
			ID: "node-with-label",
			Spec: NodeSpec{
				Availability: "active",
				Labels: map[string]string{
					"zone": "eu-west",
				},
			},
		},
		{
			ID: "node-without-label",
			Spec: NodeSpec{
				Availability: "active",
			},
		},
	}

	count, err := countEligibleNodes(nodes, []string{"node.labels.zone != eu-west"})
	if err != nil {
		t.Fatalf("countEligibleNodes returned error: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected 1 eligible node, got %d", count)
	}
}

func TestCountEligibleNodes_UnsupportedConstraintKey(t *testing.T) {
	nodes := []Node{
		{
			ID: "node-1",
			Spec: NodeSpec{
				Availability: "active",
			},
		},
	}

	_, err := countEligibleNodes(nodes, []string{"service.labels.foo == bar"})
	if err == nil {
		t.Fatal("expected error for unsupported constraint key, got nil")
	}
}

func TestEffectiveReplicatedDesired_NoMaxPerNode(t *testing.T) {
	desired := effectiveReplicatedDesired(5, 1, 0)
	if desired != 5 {
		t.Fatalf("expected desired replicas to remain 5, got %d", desired)
	}
}

func TestEffectiveReplicatedDesired_CappedByPlacementCapacity(t *testing.T) {
	desired := effectiveReplicatedDesired(5, 2, 2)
	if desired != 4 {
		t.Fatalf("expected desired replicas to be capped at 4, got %d", desired)
	}
}

func TestEffectiveReplicatedDesired_WithinPlacementCapacity(t *testing.T) {
	desired := effectiveReplicatedDesired(3, 2, 2)
	if desired != 3 {
		t.Fatalf("expected desired replicas to remain 3, got %d", desired)
	}
}
