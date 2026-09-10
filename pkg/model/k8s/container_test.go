// Copyright 2026 Arista Networks, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package k8s

import (
	"testing"

	"github.com/altinity/clickhouse-operator/pkg/apis/swversion"

	core "k8s.io/api/core/v1"
)

func TestContainerGetImageTag(t *testing.T) {
	const digest = "sha256:e9a556c337313d13eb790034a313ab7658eea965198ea0c7bcb0b2bb90b5c4ee"

	tests := []struct {
		name      string
		image     string
		wantTag   string
		wantFound bool
	}{
		{
			name:      "version tag with digest",
			image:     "clickhouse/clickhouse-server:25.9.2.1-alpine@" + digest,
			wantTag:   "25.9.2.1-alpine",
			wantFound: true,
		},
		{
			name:      "version tag without digest",
			image:     "clickhouse/clickhouse-server:25.9.2.1-alpine",
			wantTag:   "25.9.2.1-alpine",
			wantFound: true,
		},
		{
			name:      "registry port with version tag and digest",
			image:     "registry.example:5000/clickhouse-server:25.9.2.1-alpine@" + digest,
			wantTag:   "25.9.2.1-alpine",
			wantFound: true,
		},
		{
			name:      "http scheme with version tag and digest",
			image:     "https://registry.example/clickhouse-server:25.9.2.1-alpine@" + digest,
			wantTag:   "25.9.2.1-alpine",
			wantFound: true,
		},
		{
			name:      "digest only",
			image:     "clickhouse/clickhouse-server@" + digest,
			wantFound: false,
		},
		{
			name:      "latest with digest remains unknown",
			image:     "clickhouse/clickhouse-server:latest@" + digest,
			wantFound: false,
		},
		{
			name:      "untagged image keeps existing latest behavior",
			image:     "clickhouse/clickhouse-server",
			wantTag:   "latest",
			wantFound: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTag, gotFound := ContainerGetImageTag(&core.Container{Image: tt.image})
			if gotTag != tt.wantTag || gotFound != tt.wantFound {
				t.Fatalf("ContainerGetImageTag(%q) = (%q, %t), want (%q, %t)", tt.image, gotTag, gotFound, tt.wantTag, tt.wantFound)
			}
		})
	}
}

func TestContainerGetImageTagWithDigestNormalizesVersion(t *testing.T) {
	image := "clickhouse/clickhouse-server:25.9.2.1-alpine@sha256:e9a556c337313d13eb790034a313ab7658eea965198ea0c7bcb0b2bb90b5c4ee"
	tag, ok := ContainerGetImageTag(&core.Container{Image: image})
	if !ok {
		t.Fatalf("ContainerGetImageTag(%q) did not return a tag", image)
	}
	version := swversion.NewSoftWareVersionFromTag(tag)
	if version == nil || version.String() != "25.9.2" {
		t.Fatalf("NewSoftWareVersionFromTag(%q) = %v, want 25.9.2", tag, version)
	}
}
