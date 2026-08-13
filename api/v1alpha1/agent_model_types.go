package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ModelPhase string

const (
	ModelPhaseNone         ModelPhase = ""
	ModelPhasePending      ModelPhase = "Pending"
	ModelPhaseCreating     ModelPhase = "Creating"
	ModelPhaseSynchronized ModelPhase = "Synchronized"
	ModelPhaseFailed       ModelPhase = "Failed"
	ModelPhasePaused       ModelPhase = "Paused"
)

// AgentModelSpec defines the desired state of AgentModel
type AgentModelSpec struct {
	// ID is the unique identifier for the model.
	ID string `json:"id" validate:"required"`
	// Name is the human-readable name of the model.
	Name string `json:"name" validate:"required"`
	// Classifier is the classifier for the model.
	Classifier string `json:"classifier"`
	// Priority is the priority of the model.
	Priority int `json:"priority"`
}

// AgentModelStatus defines the observed state of AgentModel
type AgentModelStatus struct {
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

// AgentModel is the Schema for the agent models API
type AgentModel struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AgentSkillSpec   `json:"spec,omitempty"`
	Status AgentSkillStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// AgentModelList contains a list of AgentModel
type AgentModelList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AgentModel `json:"items"`
}

func init() {
	SchemeBuilder.Register(&AgentModel{}, &AgentModelList{})
}
