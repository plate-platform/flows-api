package services

import (
	"context"
	"encoding/json"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// KpackClient handles kpack Image CRD operations
type KpackClient struct {
	client    dynamic.Interface
	namespace string
}

// NewKpackClient creates a new kpack client
func NewKpackClient(namespace string) (*KpackClient, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		// Fall back to kubeconfig for local development
		kubeconfig := clientcmd.NewDefaultClientConfigLoadingRules().GetDefaultFilename()
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			return nil, fmt.Errorf("failed to create k8s config: %w", err)
		}
	}

	client, err := dynamic.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create dynamic client: %w", err)
	}

	return &KpackClient{
		client:    client,
		namespace: namespace,
	}, nil
}

var imageGVR = schema.GroupVersionResource{
	Group:    "kpack.io",
	Version:  "v1alpha2",
	Resource: "images",
}

// KpackImageSpec represents the spec section of a kpack Image
type KpackImageSpec struct {
	Tag                string            `json:"tag"`
	Builder            KpackBuilderRef   `json:"builder"`
	ServiceAccountName string            `json:"serviceAccountName,omitempty"`
	Source             KpackSource       `json:"source"`
	Build              *KpackBuild       `json:"build,omitempty"`
	Cache              *KpackCache       `json:"cache,omitempty"`
	Env                []KpackEnvVar     `json:"env,omitempty"`
}

type KpackBuilderRef struct {
	Name  string `json:"name,omitempty"`
	Kind  string `json:"kind,omitempty"` // Builder or ClusterBuilder
	Image string `json:"image,omitempty"` // Pre-built builder image (alternative to Name/Kind)
}

type KpackSource struct {
	Git   *KpackGitSource   `json:"git,omitempty"`
	Blob  *KpackBlobSource  `json:"blob,omitempty"`
	Registry *KpackRegistrySource `json:"registry,omitempty"`
}

type KpackGitSource struct {
	URL      string `json:"url"`
	Revision string `json:"revision,omitempty"`
}

type KpackBlobSource struct {
	URL string `json:"url"`
}

type KpackRegistrySource struct {
	Image string `json:"image"`
}

type KpackBuild struct {
	Env []KpackEnvVar `json:"env,omitempty"`
}

type KpackCache struct {
	Volume *KpackCacheVolume `json:"volume,omitempty"`
}

type KpackCacheVolume struct {
	Size string `json:"size,omitempty"`
}

type KpackEnvVar struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// KpackImageStatus represents the status of a kpack Image
type KpackImageStatus struct {
	Conditions     []KpackCondition `json:"conditions,omitempty"`
	LatestImage    string          `json:"latestImage,omitempty"`
	LatestBuildRef string          `json:"latestBuildRef,omitempty"`
	BuildCounter   int64           `json:"buildCounter,omitempty"`
}

type KpackCondition struct {
	Type   string `json:"type"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`
}

// CreateImage creates a new kpack Image resource
func (k *KpackClient) CreateImage(ctx context.Context, name string, spec KpackImageSpec) error {
	image := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "kpack.io/v1alpha2",
			"kind":       "Image",
			"metadata": map[string]interface{}{
				"name":      name,
				"namespace": k.namespace,
			},
		},
	}

	// Convert spec to map
	specBytes, err := json.Marshal(spec)
	if err != nil {
		return fmt.Errorf("marshaling spec: %w", err)
	}

	var specMap map[string]interface{}
	if err := json.Unmarshal(specBytes, &specMap); err != nil {
		return fmt.Errorf("unmarshaling spec: %w", err)
	}

	image.Object["spec"] = specMap

	_, err = k.client.Resource(imageGVR).Namespace(k.namespace).Create(ctx, image, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("creating Image: %w", err)
	}

	return nil
}

// GetImage retrieves a kpack Image resource
func (k *KpackClient) GetImage(ctx context.Context, name string) (*unstructured.Unstructured, error) {
	image, err := k.client.Resource(imageGVR).Namespace(k.namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("getting Image: %w", err)
	}

	return image, nil
}

// GetImageStatus retrieves the status of a kpack Image
func (k *KpackClient) GetImageStatus(ctx context.Context, name string) (*KpackImageStatus, error) {
	image, err := k.GetImage(ctx, name)
	if err != nil {
		return nil, err
	}

	statusMap, found, err := unstructured.NestedMap(image.Object, "status")
	if err != nil || !found {
		return nil, fmt.Errorf("status not found or error accessing it: %w", err)
	}

	statusBytes, err := json.Marshal(statusMap)
	if err != nil {
		return nil, fmt.Errorf("marshaling status: %w", err)
	}

	var status KpackImageStatus
	if err := json.Unmarshal(statusBytes, &status); err != nil {
		return nil, fmt.Errorf("unmarshaling status: %w", err)
	}

	return &status, nil
}

// UpdateImage updates an existing kpack Image resource
func (k *KpackClient) UpdateImage(ctx context.Context, name string, spec KpackImageSpec) error {
	image, err := k.GetImage(ctx, name)
	if err != nil {
		return err
	}

	// Convert spec to map
	specBytes, err := json.Marshal(spec)
	if err != nil {
		return fmt.Errorf("marshaling spec: %w", err)
	}

	var specMap map[string]interface{}
	if err := json.Unmarshal(specBytes, &specMap); err != nil {
		return fmt.Errorf("unmarshaling spec: %w", err)
	}

	image.Object["spec"] = specMap

	_, err = k.client.Resource(imageGVR).Namespace(k.namespace).Update(ctx, image, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("updating Image: %w", err)
	}

	return nil
}

// DeleteImage deletes a kpack Image resource
func (k *KpackClient) DeleteImage(ctx context.Context, name string) error {
	err := k.client.Resource(imageGVR).Namespace(k.namespace).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("deleting Image: %w", err)
	}

	return nil
}

// ListImages lists all kpack Images in the namespace
func (k *KpackClient) ListImages(ctx context.Context) (*unstructured.UnstructuredList, error) {
	images, err := k.client.Resource(imageGVR).Namespace(k.namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing Images: %w", err)
	}

	return images, nil
}
