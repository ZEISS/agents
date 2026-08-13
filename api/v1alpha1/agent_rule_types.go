package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type RulePhase string

const (
	RulePhaseNone         RulePhase = ""
	RulePhasePending      RulePhase = "Pending"
	RulePhaseCreating     RulePhase = "Creating"
	RulePhaseSynchronized RulePhase = "Synchronized"
	RulePhaseFailed       RulePhase = "Failed"
	RulePhasePaused       RulePhase = "Paused"
)

// AgentRuleSpec defines the desired state of AgentRule
type AgentRuleSpec struct {
	// ID is the unique identifier of the rule.
	ID string `json:"id" validate:"required"`
	// Name is the name of the rule.
	Name string `json:"name" validate:"required"`
	// Description is the description of the rule.
	Description string `json:"description"`
	// Rules is a list of rules for the rule.
	Rules map[string][]string `json:"rules" validate:"required"`
}

// AgentRuleStatus defines the observed state of AgentRule
type AgentRuleStatus struct {
	// Conditions is an array of conditions that the operator is currently in.
	Conditions []metav1.Condition `json:"conditions,omitempty" optional:"true"`
	// Phase is the current phase of the operator.
	//
	// +kubebuilder:validation:Enum={None,Pending,Creating,Synchronized,Failed}
	Phase SkillPhase `json:"phase"`
	// ControlPaused is a flag that indicates if the operator is paused.
	ControlPaused bool `json:"controlPaused,omitempty" optional:"true"`
	// LastUpdate is the timestamp of the last update.
	LastUpdate metav1.Time `json:"lastUpdate,omitempty"`
}

// +genclient
// +genclient:nonNamespaced
// +genreconciler
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// AgentRule is the Schema for the agent rules API
type AgentRule struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AgentSkillSpec   `json:"spec,omitempty"`
	Status AgentSkillStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// AgentRuleList contains a list of AgentRule
type AgentRuleList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AgentRule `json:"items"`
}

func init() {
	SchemeBuilder.Register(&AgentRule{}, &AgentRuleList{})
}
