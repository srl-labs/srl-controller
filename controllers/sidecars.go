package controllers

import (
	srlinuxv1 "github.com/srl-labs/srl-controller/api/v1"
	corev1 "k8s.io/api/core/v1"
)

// applySidecars appends optional sidecar containers, extra volumes, and
// shareProcessNamespace from SrlinuxSpec onto the managed Pod.
func applySidecars(s *srlinuxv1.Srlinux, pod *corev1.Pod) {
	if s == nil || pod == nil {
		return
	}
	if len(s.Spec.ExtraContainers) > 0 {
		pod.Spec.Containers = append(pod.Spec.Containers, s.Spec.ExtraContainers...)
	}
	if len(s.Spec.ExtraInitContainers) > 0 {
		pod.Spec.InitContainers = append(pod.Spec.InitContainers, s.Spec.ExtraInitContainers...)
	}
	if len(s.Spec.ExtraVolumes) > 0 {
		pod.Spec.Volumes = append(pod.Spec.Volumes, s.Spec.ExtraVolumes...)
	}
	if s.Spec.ShareProcessNamespace != nil && *s.Spec.ShareProcessNamespace {
		share := true
		pod.Spec.ShareProcessNamespace = &share
	}
}
