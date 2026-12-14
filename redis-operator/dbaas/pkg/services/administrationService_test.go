package service

import (
	"context"
	"testing"

	"github.com/Netcracker/qubership-dbaas-adapter-core/pkg/dao"
	"github.com/Netcracker/qubership-nosqldb-operator-core/pkg/constants"
	"go.uber.org/zap"
	v12 "k8s.io/api/apps/v1"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func dropDeployment(t *testing.T, objs ...client.Object) dao.DbResource {
	t.Helper()
	adminService := &AdministrationService{
		logger:                  zap.NewNop(),
		kubeClient:              fake.NewClientBuilder().WithObjects(objs...).Build(),
		namespace:               "redis",
		defaultRedisDbStartWait: 1,
	}
	return adminService.DropResources(context.Background(), []dao.DbResource{{Kind: "Deployment", Name: "db"}})[0]
}

func TestDropResources_DeploymentDeletedWhenPodsAreGone(t *testing.T) {
	deployment := &v12.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "db", Namespace: "redis"}}
	if res := dropDeployment(t, deployment); res.Status != dao.DELETED {
		t.Fatalf("expected DELETED, got %+v", res)
	}
}

func TestDropResources_DeploymentFailsWhileRedisPodIsAlive(t *testing.T) {
	deployment := &v12.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "db", Namespace: "redis"}}
	pod := &v1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "db-0", Namespace: "redis", Labels: map[string]string{constants.Name: "db"}}}
	if res := dropDeployment(t, deployment, pod); res.Status != dao.DELETE_FAILED {
		t.Fatalf("expected DELETE_FAILED while the Redis pod is alive, got %+v", res)
	}
}
