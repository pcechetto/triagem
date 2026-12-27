package collect

import (
	"context"
	"fmt"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	"github.com/pcechetto/triagem/internal/evidence"
)

// CollectPod builds the package of a pod. It returns an error only when the pod
// itself cannot be read; any other failure becomes a gap in the package.
func (c *Collector) CollectPod(ctx context.Context, ns, name string) (*evidence.Package, error) {
	return c.collectPod(ctx, ns, name, reads{})
}

// collectPod uses what the collection has already read, and adds to it.
func (c *Collector) collectPod(ctx context.Context, ns, name string, rd reads) (*evidence.Package, error) {
	pod, err := c.readPod(ctx, rd, ns, name)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil, &TargetError{Input: name, NotFound: true, msg: c.Msg.Tf("pod %s/%s not found (check namespace and context)", ns, name)}
		}
		return nil, fmt.Errorf(c.Msg.T("reading pod %s/%s: %w"), ns, name, err)
	}

	run := c.newRun("pod", ns+"/"+name)
	run.reads = rd
	p := run.p
	p.Pod = summarizePod(pod)

	if data, err := PodYAML(pod); err == nil {
		p.AddFile("pod.yaml", data)
	} else {
		p.Gap(evidence.GapRawManifestFailed, c.Msg.Tf("pod.yaml not generated: %v", err))
	}

	for _, uid := range podUIDs(pod) {
		if evs, err := c.eventsByUID(ctx, run.reads, ns, uid); err == nil {
			run.addEvents(evs)
		} else {
			run.p.Interrupted = run.p.Interrupted || Temporary(err)
			run.gapOnce(evidence.GapEventsNotListed, c.Msg.Tf("pod events not listed: %v", err))
		}
	}

	c.collectClaims(ctx, pod, run)
	c.collectHolders(ctx, pod, run)
	c.collectOwners(ctx, pod, run)
	if m, err := c.PodMetrics(ctx, ns, name); err == nil {
		p.Pod.Metrics = m
	} else {
		c.metricsGap(ctx, run, "Pod/"+name, err)
	}

	// Before the logs, which come from the kubelet: when the node is down, waiting
	// for them could end the collection without its cause.
	// A pod without a node (Pending) is not a gap: the fact already shows in keyFacts.
	if pod.Spec.NodeName != "" {
		if err := c.collectNode(ctx, pod.Spec.NodeName, ns, run); err != nil {
			run.unread(evidence.GapNodeNotRead, err, c.Msg.Tf("node %s not read: %v", pod.Spec.NodeName, err))
		}
	}
	c.collectLogs(ctx, pod, run)
	if ephemeral := pod.Spec.EphemeralContainers; len(ephemeral) > 0 {
		names := make([]string, len(ephemeral))
		for i, e := range ephemeral {
			names[i] = e.Name
		}
		p.Gap(evidence.GapEphemeralContainerOmitted, c.Msg.Tf("logs of the ephemeral containers (kubectl debug) not collected, and their state is only in raw/pod.yaml: %s", strings.Join(names, ", ")))
	}

	run.finish()
	return p, nil
}

// collectClaims reads the PersistentVolumeClaims of the pod's volumes and their
// events (ProvisioningFailed, for example). A claim that does not exist is data
// (Missing), not a gap; one that cannot be read is a gap.
func (c *Collector) collectClaims(ctx context.Context, pod *corev1.Pod, run *collectRun) {
	p := run.p
	for _, v := range pod.Spec.Volumes {
		var name string
		switch {
		case v.PersistentVolumeClaim != nil:
			name = v.PersistentVolumeClaim.ClaimName
		case v.Ephemeral != nil:
			name = pod.Name + "-" + v.Name // name of the claim the ephemeral volume controller creates
		default:
			continue
		}
		cl := evidence.Claim{Name: name, Volume: v.Name}
		pvc, err := c.readClaim(ctx, run.reads, pod.Namespace, name)
		switch {
		case apierrors.IsNotFound(err):
			cl.Missing = true
		case err != nil:
			run.unread(evidence.GapClaimNotRead, err, c.Msg.Tf("PersistentVolumeClaim %s not read: %v", name, err))
		default:
			cl.Phase = string(pvc.Status.Phase)
			if pvc.Spec.StorageClassName != nil {
				cl.StorageClass = *pvc.Spec.StorageClassName
			}
			for _, m := range pvc.Spec.AccessModes {
				cl.AccessModes = append(cl.AccessModes, string(m))
			}
			if q, ok := pvc.Spec.Resources.Requests[corev1.ResourceStorage]; ok {
				cl.Requested = q.String()
			}
			if q, ok := pvc.Status.Capacity[corev1.ResourceStorage]; ok {
				cl.Capacity = q.String()
			}
			cl.VolumeName = pvc.Spec.VolumeName
			if evs, err := c.eventsByUID(ctx, run.reads, pod.Namespace, pvc.UID); err == nil {
				run.addEvents(evs)
			} else {
				run.unread(evidence.GapEventsNotListed, err, c.Msg.Tf("events of PersistentVolumeClaim %s not listed: %v", name, err))
			}
		}
		p.Pod.Claims = append(p.Pod.Claims, cl)
	}
}

// collectOwners follows the controller chain Pod -> ReplicaSet -> Deployment.
// For other owners (StatefulSet, DaemonSet, Job) it records only the reference and
// their events, since the RBAC does not grant reading them.
func (c *Collector) collectOwners(ctx context.Context, pod *corev1.Pod, run *collectRun) {
	ref := metav1.GetControllerOf(pod)
	if ref == nil {
		return
	}
	p := run.p
	if ref.Kind != "ReplicaSet" {
		p.Pod.Owners = append(p.Pod.Owners, evidence.Owner{Kind: ref.Kind, Name: ref.Name})
		if ref.Kind == "Node" { // of a static pod: collectNode reads its events
			return
		}
		if evs, err := c.eventsByUID(ctx, run.reads, pod.Namespace, ref.UID); err == nil {
			run.addEvents(evs)
		} else {
			run.unread(evidence.GapEventsNotListed, err, c.Msg.Tf("events of %s %s not listed: %v", ref.Kind, ref.Name, err))
		}
		return
	}

	rs, err := c.readReplicaSet(ctx, run.reads, pod.Namespace, ref.Name)
	if err != nil {
		p.Pod.Owners = append(p.Pod.Owners, evidence.Owner{Kind: ref.Kind, Name: ref.Name})
		run.unread(evidence.GapOwnerNotRead, err, c.Msg.Tf("ReplicaSet %s not read: %v", ref.Name, err))
		return
	}
	desired := int32(1)
	if rs.Spec.Replicas != nil {
		desired = *rs.Spec.Replicas
	}
	// ReplicaSet revision, image and creation: they show whether the pod is from a recent rollout.
	summary := summarizeRS(rs, "")
	p.Pod.Owners = append(p.Pod.Owners, evidence.Owner{
		Kind: "ReplicaSet", Name: rs.Name,
		Detail:    c.Msg.Tf("replicas ready %d/%d", rs.Status.ReadyReplicas, desired),
		Revision:  summary.Revision,
		Images:    summary.Images,
		CreatedAt: utc(rs.CreationTimestamp.Time),
		Desired:   ptr(desired),
		Ready:     ptr(rs.Status.ReadyReplicas),
	})
	// ReplicaSet events show, for example, FailedCreate due to quota.
	if evs, err := c.eventsByUID(ctx, run.reads, pod.Namespace, rs.UID); err == nil {
		run.addEvents(evs)
	} else {
		run.unread(evidence.GapEventsNotListed, err, c.Msg.Tf("events of ReplicaSet %s not listed: %v", rs.Name, err))
	}

	dref := metav1.GetControllerOf(rs)
	if dref == nil {
		return
	}
	if dref.Kind != "Deployment" {
		p.Pod.Owners = append(p.Pod.Owners, evidence.Owner{Kind: dref.Kind, Name: dref.Name})
		return
	}
	d, err := c.readDeployment(ctx, run.reads, pod.Namespace, dref.Name)
	if err != nil {
		p.Pod.Owners = append(p.Pod.Owners, evidence.Owner{Kind: dref.Kind, Name: dref.Name})
		run.unread(evidence.GapOwnerNotRead, err, c.Msg.Tf("Deployment %s not read: %v", dref.Name, err))
		return
	}
	desired = 1
	if d.Spec.Replicas != nil {
		desired = *d.Spec.Replicas
	}
	p.Pod.Owners = append(p.Pod.Owners, evidence.Owner{
		Kind: "Deployment", Name: d.Name,
		Detail:   c.Msg.Tf("replicas ready %d/%d, updated %d", d.Status.ReadyReplicas, desired, d.Status.UpdatedReplicas),
		Revision: d.Annotations[revisionAnnotation],
		Desired:  ptr(desired),
		Ready:    ptr(d.Status.ReadyReplicas),
		Updated:  ptr(d.Status.UpdatedReplicas),
	})
}

func summarizePod(pod *corev1.Pod) *evidence.Pod {
	r := &evidence.Pod{
		Namespace: pod.Namespace,
		Name:      pod.Name,
		UID:       string(pod.UID),
		Phase:     string(pod.Status.Phase),
		Reason:    pod.Status.Reason,
		Message:   maskMessage(pod.Status.Message),
		NodeName:  pod.Spec.NodeName,
		QoS:       string(pod.Status.QOSClass),
		CreatedAt: pod.CreationTimestamp.Time.UTC(),
	}
	if res := pod.Spec.Resources; res != nil {
		r.Limits = resources(res.Limits)
	}
	if d := pod.DeletionTimestamp; d != nil {
		r.DeletionTimestamp = utc(d.Time)
		r.Finalizers = pod.Finalizers
	}
	for _, cnd := range pod.Status.Conditions {
		r.Conditions = append(r.Conditions, evidence.Condition{
			Type: string(cnd.Type), Status: string(cnd.Status),
			Reason: cnd.Reason, Message: maskMessage(cnd.Message),
			LastTransition: utc(cnd.LastTransitionTime.Time),
		})
	}

	status := map[string]*corev1.ContainerStatus{}
	for i := range pod.Status.InitContainerStatuses {
		status[pod.Status.InitContainerStatuses[i].Name] = &pod.Status.InitContainerStatuses[i]
	}
	for i := range pod.Status.ContainerStatuses {
		status[pod.Status.ContainerStatuses[i].Name] = &pod.Status.ContainerStatuses[i]
	}
	for _, ct := range pod.Spec.InitContainers {
		rc := summarizeContainer(ct, status[ct.Name], true)
		rc.Sidecar = isSidecar(ct)
		r.Containers = append(r.Containers, rc)
	}
	for _, ct := range pod.Spec.Containers {
		r.Containers = append(r.Containers, summarizeContainer(ct, status[ct.Name], false))
	}
	r.Ready = readyCount(pod)
	return r
}

// isSidecar tells a native sidecar: an init container that keeps running
// beside the others (restartPolicy Always).
func isSidecar(ct corev1.Container) bool {
	return ct.RestartPolicy != nil && *ct.RestartPolicy == corev1.ContainerRestartPolicyAlways
}

// podUIDs are the UIDs that the events of a pod may have. Of a static pod the API has only
// the mirror, and the kubelet writes the events with the UID that the pod has on the node.
func podUIDs(pod *corev1.Pod) []types.UID {
	uids := []types.UID{pod.UID}
	if uid := types.UID(pod.Annotations[corev1.MirrorPodAnnotationKey]); uid != "" && uid != pod.UID {
		uids = append(uids, uid)
	}
	return uids
}

func sidecarNames(pod *corev1.Pod) map[string]bool {
	names := map[string]bool{}
	for _, ct := range pod.Spec.InitContainers {
		if isSidecar(ct) {
			names[ct.Name] = true
		}
	}
	return names
}

// readyCount counts like kubectl's READY column: the regular containers and
// the native sidecars, a sidecar being ready once started and ready.
func readyCount(pod *corev1.Pod) string {
	sidecars := sidecarNames(pod)
	ready := 0
	for _, st := range pod.Status.ContainerStatuses {
		if st.Ready {
			ready++
		}
	}
	for _, st := range pod.Status.InitContainerStatuses {
		if sidecars[st.Name] && st.Ready && st.Started != nil && *st.Started {
			ready++
		}
	}
	return fmt.Sprintf("%d/%d", ready, len(pod.Spec.Containers)+len(sidecars))
}

func summarizeContainer(ct corev1.Container, st *corev1.ContainerStatus, init bool) evidence.Container {
	c := evidence.Container{
		Name:     ct.Name,
		Init:     init,
		Image:    ct.Image,
		Requests: resources(ct.Resources.Requests),
		Limits:   resources(ct.Resources.Limits),
		Probes:   probes(ct),
		Env:      envRefs(ct),
	}
	if st == nil {
		c.State = evidence.State{Type: "unknown"}
		return c
	}
	c.ImageID = st.ImageID
	c.Ready = st.Ready
	c.RestartCount = st.RestartCount
	c.State = stateFrom(st.State)
	if t := st.LastTerminationState.Terminated; t != nil {
		c.LastTermination = terminationFrom(t)
	}
	return c
}

func stateFrom(s corev1.ContainerState) evidence.State {
	switch {
	case s.Running != nil:
		return evidence.State{Type: "running", StartedAt: utc(s.Running.StartedAt.Time)}
	case s.Waiting != nil:
		return evidence.State{Type: "waiting", Reason: s.Waiting.Reason, Message: maskReason(s.Waiting.Reason, s.Waiting.Message)}
	case s.Terminated != nil:
		t := terminationFrom(s.Terminated)
		return evidence.State{Type: "terminated", Reason: t.Reason, Message: t.Message, Termination: t}
	}
	return evidence.State{Type: "unknown"}
}

func terminationFrom(t *corev1.ContainerStateTerminated) *evidence.Termination {
	return &evidence.Termination{
		Reason:     t.Reason,
		Message:    maskOutput(t.Message),
		ExitCode:   t.ExitCode,
		Signal:     t.Signal,
		StartedAt:  utc(t.StartedAt.Time),
		FinishedAt: utc(t.FinishedAt.Time),
	}
}

func resources(l corev1.ResourceList) map[string]string {
	if len(l) == 0 {
		return nil
	}
	m := make(map[string]string, len(l))
	for k, v := range l {
		m[string(k)] = v.String()
	}
	return m
}

func probes(ct corev1.Container) []evidence.Probe {
	var out []evidence.Probe
	for _, p := range []struct {
		kind string
		pr   *corev1.Probe
	}{{"startup", ct.StartupProbe}, {"liveness", ct.LivenessProbe}, {"readiness", ct.ReadinessProbe}} {
		if p.pr == nil {
			continue
		}
		out = append(out, evidence.Probe{
			Type: p.kind, Action: probeAction(p.pr.ProbeHandler),
			InitialDelay: p.pr.InitialDelaySeconds, Period: p.pr.PeriodSeconds, Timeout: p.pr.TimeoutSeconds,
			SuccessThreshold: p.pr.SuccessThreshold, FailureThreshold: p.pr.FailureThreshold,
		})
	}
	return out
}

func probeAction(h corev1.ProbeHandler) string {
	switch {
	case h.HTTPGet != nil:
		scheme := strings.ToLower(string(h.HTTPGet.Scheme))
		if scheme == "" {
			scheme = "http"
		}
		return fmt.Sprintf("httpGet %s :%s%s", scheme, h.HTTPGet.Port.String(), maskOutput(h.HTTPGet.Path))
	case h.TCPSocket != nil:
		return "tcpSocket :" + h.TCPSocket.Port.String()
	case h.GRPC != nil:
		return fmt.Sprintf("grpc :%d", h.GRPC.Port)
	case h.Exec != nil:
		command := slices.Clone(h.Exec.Command)
		maskCommand(command)
		return "exec " + maskOutput(strings.Join(command, " "))
	}
	return "desconhecida"
}

// envRefs lists variable names and sources; the value never leaves the cluster.
func envRefs(ct corev1.Container) []evidence.EnvRef {
	var out []evidence.EnvRef
	for _, ef := range ct.EnvFrom {
		name := ef.Prefix + "*"
		switch {
		case ef.SecretRef != nil:
			out = append(out, evidence.EnvRef{Name: name, Source: "envFrom secret " + ef.SecretRef.Name})
		case ef.ConfigMapRef != nil:
			out = append(out, evidence.EnvRef{Name: name, Source: "envFrom configMap " + ef.ConfigMapRef.Name})
		}
	}
	for _, e := range ct.Env {
		// The source is structured data, such as "secret db/url": it stays in English in every language.
		source := "literal, redacted"
		if e.Value == "" {
			source = "literal, empty"
		}
		if v := e.ValueFrom; v != nil {
			switch {
			case v.SecretKeyRef != nil:
				source = "secret " + v.SecretKeyRef.Name + "/" + v.SecretKeyRef.Key
			case v.ConfigMapKeyRef != nil:
				source = "configMap " + v.ConfigMapKeyRef.Name + "/" + v.ConfigMapKeyRef.Key
			case v.FieldRef != nil:
				source = "fieldRef " + v.FieldRef.FieldPath
			case v.ResourceFieldRef != nil:
				source = "resourceFieldRef " + v.ResourceFieldRef.Resource
			case v.FileKeyRef != nil:
				source = "fileKeyRef " + v.FileKeyRef.VolumeName + "/" + v.FileKeyRef.Path + "/" + v.FileKeyRef.Key
			default: // a kind that this version of the API types does not have
				source = "unknown"
			}
		}
		out = append(out, evidence.EnvRef{Name: e.Name, Source: source})
	}
	return out
}
