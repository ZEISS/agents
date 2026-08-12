//go:build generate

package api

//go:generate rm -rf ../manifests/crd/bases
//go:generate go tool sigs.k8s.io/controller-tools/cmd/controller-gen object:headerFile="../hack/copyright.go.txt" paths="./..."
//go:generate go tool sigs.k8s.io/controller-tools/cmd/controller-gen rbac:roleName=manager-role crd webhook output:crd:artifacts:config=../manifests/crd/bases paths="./..."
