package controllers

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	agentsv1alpha1 "github.com/zeiss/agents/api/v1alpha1"
	"github.com/zeiss/pkg/slices"
	"github.com/zeiss/pkg/utilx"
)

// AgentSkillReconciler ...
type AgentSkillReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	Recorder events.EventRecorder
}

// NewAgentSkillReconciler ...
func NewAgentSkillReconciler(mgr ctrl.Manager) *AgentSkillReconciler {
	return &AgentSkillReconciler{
		Client:   mgr.GetClient(),
		Scheme:   mgr.GetScheme(),
		Recorder: mgr.GetEventRecorder(EventRecorderLabel),
	}
}

//+kubebuilder:rbac:groups=agents.zeiss.com,resources=agentskills,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=agents.zeiss.com,resources=agentskills/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=agents.zeiss.com,resources=agentskills/finalizers,verbs=update
//+kubebuilder:rbac:groups=,resources=secrets,verbs=get;list;watch;create;update;patch;delete

// Reconcile is the main reconciliation loop for the AgentSkillReconciler.
func (r *AgentSkillReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	skill := &agentsv1alpha1.AgentSkill{}
	if err := r.Get(ctx, req.NamespacedName, skill); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	return ctrl.Result{}, nil
}

// IsCreating is a helper function that returns true if the object is being created.
func (r *AgentSkillReconciler) IsCreating(obj *agentsv1alpha1.AgentSkill) bool {
	return utilx.Or(obj.Status.Conditions == nil, slices.Len(0, obj.Status.Conditions...))
}

// IsSynchronized is a helper function that returns true if the object is synchronized.
func (r *AgentSkillReconciler) IsSynchronized(obj *agentsv1alpha1.AgentSkill) bool {
	return obj.Status.Phase == agentsv1alpha1.SkillPhaseSynchronized
}

// IsPaused is a helper function that returns true if the object is paused.
func (r *AgentSkillReconciler) IsPaused(obj *agentsv1alpha1.AgentSkill) bool {
	return obj.Status.Phase == agentsv1alpha1.SkillPhasePaused
}

// IsControlPaused is a helper function that returns true if the control is paused.
func (r *AgentSkillReconciler) IsControlPaused(obj *agentsv1alpha1.AgentSkill) bool {
	return obj.Status.ControlPaused
}

// ManageError ...
func (r *AgentSkillReconciler) ManageError(ctx context.Context, obj *agentsv1alpha1.AgentSkill, err error) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	logger.Error(err, "reconciling operator", "operator", obj.Name)

	return ctrl.Result{}, nil
}

// ManageSuccess ...
func (r *AgentSkillReconciler) ManageSuccess(ctx context.Context, obj *agentsv1alpha1.AgentSkill) (ctrl.Result, error) {
	obj.Status.Phase = agentsv1alpha1.SkillPhaseSynchronized
	obj.Status.LastUpdate = metav1.Now()

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *AgentSkillReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&agentsv1alpha1.AgentSkill{}).
		Owns(&agentsv1alpha1.Agent{}).
		WithEventFilter(predicate.Or(predicate.GenerationChangedPredicate{}, predicate.LabelChangedPredicate{})).
		Complete(r)
}
