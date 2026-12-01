package controllers

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"

	apiv1alpha1 "github.com/muhammadehmed123/k8s-time-based-scaler/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

type countingClient struct {
	client.Client
	updates int
}

func (c *countingClient) Update(ctx context.Context, obj client.Object, opts ...client.UpdateOption) error {
	c.updates++
	return c.Client.Update(ctx, obj, opts...)
}

func TestScaleDeploymentUpdatesOnlyWhenReplicaCountChanges(t *testing.T) {
	targetReplicas := int32(3)
	oneReplica := int32(1)

	tests := []struct {
		name           string
		current        *int32
		wantUpdate     bool
	}{
		{
			name:       "replica count already matches",
			current:    &targetReplicas,
			wantUpdate: false,
		},
		{
			name:       "replica count differs",
			current:    &oneReplica,
			wantUpdate: true,
		},
		{
			name:       "replica count is unset",
			current:    nil,
			wantUpdate: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := runtime.NewScheme()
			if err := appsv1.AddToScheme(scheme); err != nil {
				t.Fatalf("register Deployment API: %v", err)
			}
			if err := apiv1alpha1.AddToScheme(scheme); err != nil {
				t.Fatalf("register Scaler API: %v", err)
			}

			deployment := &appsv1.Deployment{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "web",
					Namespace: "default",
				},
				Spec: appsv1.DeploymentSpec{Replicas: tt.current},
			}
			scaler := &apiv1alpha1.Scaler{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "web-scaler",
					Namespace: "default",
				},
				Spec: apiv1alpha1.ScalerSpec{
					Deployments: []apiv1alpha1.NamespacedName{
						{Name: "web", Namespace: "default"},
					},
				},
			}

			baseClient := fake.NewClientBuilder().
				WithScheme(scheme).
				WithStatusSubresource(scaler).
				WithObjects(deployment, scaler).
				Build()
			trackedClient := &countingClient{Client: baseClient}
			reconciler := &ScalerReconciler{Client: trackedClient}

			err := scaleDeployment(scaler, reconciler, context.Background(), targetReplicas)
			if err != nil {
				t.Fatalf("scaleDeployment() error = %v", err)
			}

			if gotUpdate := trackedClient.updates > 0; gotUpdate != tt.wantUpdate {
				t.Errorf("Deployment update = %t, want %t", gotUpdate, tt.wantUpdate)
			}

			updated := &appsv1.Deployment{}
			err = baseClient.Get(context.Background(), types.NamespacedName{
				Name:      "web",
				Namespace: "default",
			}, updated)
			if err != nil {
				t.Fatalf("get updated Deployment: %v", err)
			}
			if updated.Spec.Replicas == nil {
				t.Fatal("Deployment replicas are unset after scaling")
			}
			if *updated.Spec.Replicas != targetReplicas {
				t.Errorf("Deployment replicas = %d, want %d", *updated.Spec.Replicas, targetReplicas)
			}
		})
	}
}
