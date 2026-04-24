package main

import (
	"fmt"
	"strings"
)

const (
	constraintEqual    = "=="
	constraintNotEqual = "!="
)

type placementConstraint struct {
	key      string
	operator string
	value    string
}

func countEligibleNodes(nodes []Node, rawConstraints []string) (int, error) {
	eligible := 0

	for _, node := range nodes {
		// Swarm does not schedule tasks on paused/drained nodes.
		if node.Spec.Availability != "" && !strings.EqualFold(node.Spec.Availability, "active") {
			continue
		}

		matches, err := nodeMatchesConstraints(node, rawConstraints)
		if err != nil {
			return 0, err
		}

		if matches {
			eligible++
		}
	}

	return eligible, nil
}

func nodeMatchesConstraints(node Node, rawConstraints []string) (bool, error) {
	for _, raw := range rawConstraints {
		if strings.TrimSpace(raw) == "" {
			continue
		}

		constraint, err := parsePlacementConstraint(raw)
		if err != nil {
			return false, err
		}

		matches, err := evaluatePlacementConstraint(node, constraint)
		if err != nil {
			return false, err
		}

		if !matches {
			return false, nil
		}
	}

	return true, nil
}

func parsePlacementConstraint(raw string) (placementConstraint, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return placementConstraint{}, fmt.Errorf("empty placement constraint")
	}

	operator := ""
	switch {
	case strings.Contains(trimmed, constraintNotEqual):
		operator = constraintNotEqual
	case strings.Contains(trimmed, constraintEqual):
		operator = constraintEqual
	default:
		return placementConstraint{}, fmt.Errorf("unsupported placement constraint operator in %q", raw)
	}

	parts := strings.SplitN(trimmed, operator, 2)
	if len(parts) != 2 {
		return placementConstraint{}, fmt.Errorf("invalid placement constraint format %q", raw)
	}

	key := strings.TrimSpace(parts[0])
	value := strings.TrimSpace(parts[1])
	value = strings.Trim(value, "'\"")

	if key == "" {
		return placementConstraint{}, fmt.Errorf("invalid placement constraint key in %q", raw)
	}

	return placementConstraint{
		key:      key,
		operator: operator,
		value:    value,
	}, nil
}

func evaluatePlacementConstraint(node Node, constraint placementConstraint) (bool, error) {
	nodeValue, exists, err := getConstraintValue(node, constraint.key)
	if err != nil {
		return false, err
	}

	expectedValue := normalizeConstraintExpectedValue(constraint.key, constraint.value)

	switch constraint.operator {
	case constraintEqual:
		if !exists {
			return false, nil
		}
		return nodeValue == expectedValue, nil

	case constraintNotEqual:
		if !exists {
			return true, nil
		}
		return nodeValue != expectedValue, nil
	}

	return false, fmt.Errorf("unsupported placement constraint operator %q", constraint.operator)
}

func normalizeConstraintExpectedValue(key, value string) string {
	switch key {
	case "node.role", "node.availability", "node.platform.os", "node.platform.arch", "node.platform.architecture":
		return strings.ToLower(value)
	default:
		return value
	}
}

func getConstraintValue(node Node, key string) (value string, exists bool, err error) {
	switch {
	case key == "node.id":
		if node.ID == "" {
			return "", false, nil
		}
		return node.ID, true, nil

	case key == "node.hostname":
		if node.Description.Hostname == "" {
			return "", false, nil
		}
		return node.Description.Hostname, true, nil

	case key == "node.role":
		if node.Spec.Role == "" {
			return "", false, nil
		}
		return strings.ToLower(node.Spec.Role), true, nil

	case key == "node.availability":
		if node.Spec.Availability == "" {
			return "", false, nil
		}
		return strings.ToLower(node.Spec.Availability), true, nil

	case key == "node.platform.os":
		if node.Description.Platform.OS == "" {
			return "", false, nil
		}
		return strings.ToLower(node.Description.Platform.OS), true, nil

	case key == "node.platform.arch":
		if node.Description.Platform.Architecture == "" {
			return "", false, nil
		}
		return strings.ToLower(node.Description.Platform.Architecture), true, nil

	case key == "node.platform.architecture":
		if node.Description.Platform.Architecture == "" {
			return "", false, nil
		}
		return strings.ToLower(node.Description.Platform.Architecture), true, nil

	case strings.HasPrefix(key, "node.labels."):
		labelKey := strings.TrimPrefix(key, "node.labels.")
		if node.Spec.Labels == nil {
			return "", false, nil
		}
		labelValue, ok := node.Spec.Labels[labelKey]
		if !ok {
			return "", false, nil
		}
		return labelValue, true, nil

	case strings.HasPrefix(key, "engine.labels."):
		labelKey := strings.TrimPrefix(key, "engine.labels.")
		labelValue, ok := getEngineLabelValue(node.Description.Engine.Labels, labelKey)
		if !ok {
			return "", false, nil
		}
		return labelValue, true, nil
	}

	return "", false, fmt.Errorf("unsupported placement constraint key %q", key)
}

func getEngineLabelValue(labels []string, key string) (string, bool) {
	if len(labels) == 0 {
		return "", false
	}

	for _, label := range labels {
		parts := strings.SplitN(label, "=", 2)
		if len(parts) == 0 {
			continue
		}

		labelKey := strings.TrimSpace(parts[0])
		if labelKey != key {
			continue
		}

		if len(parts) == 1 {
			return "", true
		}

		return strings.TrimSpace(parts[1]), true
	}

	return "", false
}

func effectiveReplicatedDesired(configuredReplicas, eligibleNodes int, maxReplicasPerNode uint64) int {
	if configuredReplicas <= 0 {
		return 0
	}

	if maxReplicasPerNode == 0 {
		return configuredReplicas
	}

	// #nosec G115 - Swarm node/replica counts are bounded operational values
	maxPossible := eligibleNodes * int(maxReplicasPerNode)
	if maxPossible < configuredReplicas {
		return maxPossible
	}

	return configuredReplicas
}
