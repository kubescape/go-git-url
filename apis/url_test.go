package apis

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsUnderPath(t *testing.T) {
	tests := []struct {
		path, base string
		want       bool
	}{
		{"k8s/deploy.yaml", "", true},
		{"k8s", "k8s", true},
		{"k8s/deploy.yaml", "k8s", true},
		{"k8s/deploy.yaml", "k8s/", true},
		{"k8s/sub/deploy.yaml", "k8s/sub", true},
		{"/k8s/deploy.yaml", "/k8s", true},
		{"k8s-old/deploy.yaml", "k8s", false},
		{"k8sx.yaml", "k8s", false},
		{"Makefile.old", "Makefile", false},
		{"k8s/deploy.yaml", "k8s/sub", false},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, IsUnderPath(tt.path, tt.base), "%q under %q", tt.path, tt.base)
	}
}
