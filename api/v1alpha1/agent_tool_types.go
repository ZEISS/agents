package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ToolPhase string

const (
	ToolPhaseNone         ToolPhase = ""
	ToolPhasePending      ToolPhase = "Pending"
	ToolPhaseCreating     ToolPhase = "Creating"
	ToolPhaseSynchronized ToolPhase = "Synchronized"
	ToolPhaseFailed       ToolPhase = "Failed"
	ToolPhasePaused       ToolPhase = "Paused"
)

// AgentToolSpec defines the desired state of AgentTool
type AgentToolSpec struct{}

// AgentToolStatus defines the observed state of AgentTool
type AgentToolStatus struct {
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

// AgentTool is the Schema for the agent tools API
type AgentTool struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AgentSkillSpec   `json:"spec,omitempty"`
	Status AgentSkillStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// AgentToolList contains a list of AgentTool
type AgentToolList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AgentTool `json:"items"`
}

func init() {
	SchemeBuilder.Register(&AgentTool{}, &AgentToolList{})
}
