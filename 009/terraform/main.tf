# 1. Managed Kubernetes Cluster (SKE) provisionieren
resource "stackit_ske_cluster" "this" {
  project_id             = var.project_id
  name                   = var.cluster_name
  kubernetes_version_min = var.kubernetes_version

  node_pools = [
    {
      name               = "pool-default"
      machine_type       = var.node_machine_type
      minimum            = 2
      maximum            = 4
      max_surge          = 1
      max_unavailable    = 0
      availability_zones = ["eu01-1"]
      volume_size        = 30
      volume_type        = "storage_premium_perf1"
    }
  ]

  maintenance = {
    enable_kubernetes_version_updates = true
    enable_machine_image_version_updates = true
    start = "02:00:00Z"
    end   = "04:00:00Z"
  }
}

# 2. Kubeconfig für den Cluster abrufen
resource "stackit_ske_kubeconfig" "this" {
  project_id   = var.project_id
  cluster_name = stackit_ske_cluster.this.name
  refresh      = true
}

# 3. ArgoCD via Helm Chart in den SKE-Cluster bootstrappen
resource "helm_release" "argocd" {
  name             = "argocd"
  repository       = "https://argoproj.github.io/argo-helm"
  chart            = "argo-cd"
  version          = "7.7.10"
  namespace        = "argocd"
  create_namespace = true

  # Für die Live-Demo: ArgoCD UI via Port-Forward ohne TLS-Redirect
  set {
    name  = "configs.params.server\\.insecure"
    value = "true"
  }

  depends_on = [stackit_ske_kubeconfig.this]
}
