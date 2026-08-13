package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type SkillPhase string

const (
	SkillPhaseNone         SkillPhase = ""
	SkillPhasePending      SkillPhase = "Pending"
	SkillPhaseCreating     SkillPhase = "Creating"
	SkillPhaseSynchronized SkillPhase = "Synchronized"
	SkillPhaseFailed       SkillPhase = "Failed"
	SkillPhasePaused       SkillPhase = "Paused"
)

// AgentSkillSpec defines the desired state of AgentSkill
type AgentSkillSpec struct {
	// The unique identifier of the skill.
	ID string `json:"id" validate:"required"`
	// The name of the skill.
	Name string `json:"name" validate:"required"`
	// Description of the skill.
	Description string `json:"description"`
	// License of the skill.
	License string `json:"license"`
	// Compatibility of the skill.
	Compatibility string `json:"compatibility"`
	// Metadata of the skill.
	Metadata map[string]string `json:"metadata"`
	// AllowedTools is a list of tools allowed for the skill.
	AllowedTools []string `json:"allowedTools"`
	// Body of the skill.
	Body string `json:"body" validate:"required"`
	// ScriptRefs is a list of script references for the skill.
	ScriptRefs []string `json:"scriptRefs"`
	// ReferenceRefs is a list of reference references for the skill.
	ReferenceRefs []string `json:"referenceRefs"`
}

// AgentSkillStatus defines the observed state of AgentSkill
type AgentSkillStatus struct {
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

// AgentSkill is the Schema for the agentskills API
type AgentSkill struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AgentSkillSpec   `json:"spec,omitempty"`
	Status AgentSkillStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// AgentSkillList contains a list of AgentSkill
type AgentSkillList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AgentSkill `json:"items"`
}

func init() {
	SchemeBuilder.Register(&AgentSkill{}, &AgentSkillList{})
}
