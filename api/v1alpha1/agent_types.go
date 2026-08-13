package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type AgentPhase string

const (
	AgentPhaseNone         AgentPhase = ""
	AgentPhasePending      AgentPhase = "Pending"
	AgentPhaseCreating     AgentPhase = "Creating"
	AgentPhaseSynchronized AgentPhase = "Synchronized"
	AgentPhaseFailed       AgentPhase = "Failed"
)

// AgentSpec defines the desired state of Agent
type AgentSpec struct {
	// ID is the unique identifier for the agent.
	ID string `json:"id" validate:"required"`
	// Name is the human-readable name of the agent.
	Name string `json:"name" validate:"required"`
	// Owner is the owner of the agent.
	Owner string `json:"owner" validate:"required"`
	// Instructions is the instructions for the agent.
	Instructions string `json:"instructions" validate:"required"`
	// Rules is a list of rules for the agent.
	RulesRefs []string `json:"rulesRefs"`
	// SkillsRefs is a list of skill references for the agent.
	SkillsRefs []string `json:"skillsRefs"`
	// ModelRefs is a list of model references for the agent.
	ModelRefs []string `json:"modelRefs"`
}

// AgentStatus defines the observed state of Agent
type AgentStatus struct {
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

// Agent is the Schema for the agents API
type Agent struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AgentSkillSpec   `json:"spec,omitempty"`
	Status AgentSkillStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// AgentList contains a list of Agent
type AgentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AgentSkill `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Agent{}, &AgentList{})
}
