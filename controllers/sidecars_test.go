package controllers

import (
	"testing"

	srlinuxv1 "github.com/srl-labs/srl-controller/api/v1"
	corev1 "k8s.io/api/core/v1"
)

func TestApplySidecars(t *testing.T) {
	share := true
	s := &srlinuxv1.Srlinux{
		Spec: srlinuxv1.SrlinuxSpec{
			ExtraContainers:       []corev1.Container{{Name: "sidecar", Image: "example/sidecar:latest"}},
			ExtraInitContainers:   []corev1.Container{{Name: "copy-helper", Image: "example/helper:latest"}},
			ExtraVolumes:          []corev1.Volume{{Name: "sidecar-cfg"}},
			ShareProcessNamespace: &share,
		},
	}
	pod := &corev1.Pod{
		Spec: corev1.PodSpec{
			InitContainers: []corev1.Container{{Name: "init-srl"}},
			Containers:     []corev1.Container{{Name: "srlinux"}},
		},
	}
	applySidecars(s, pod)
	if len(pod.Spec.Containers) != 2 || pod.Spec.Containers[1].Name != "sidecar" {
		t.Fatalf("unexpected containers: %+v", pod.Spec.Containers)
	}
	if len(pod.Spec.Volumes) != 1 || pod.Spec.Volumes[0].Name != "sidecar-cfg" {
		t.Fatalf("unexpected volumes: %+v", pod.Spec.Volumes)
	}
	if pod.Spec.ShareProcessNamespace == nil || !*pod.Spec.ShareProcessNamespace {
		t.Fatalf("expected shareProcessNamespace=true")
	}
}
