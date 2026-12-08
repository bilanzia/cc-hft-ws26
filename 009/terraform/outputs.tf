output "cluster_name" {
  description = "Name des provisionierten SKE-Clusters"
  value       = stackit_ske_cluster.this.name
}

output "kubeconfig_raw" {
  description = "Kubeconfig für den Zugriff per kubectl (terraform output -raw kubeconfig_raw > kubeconfig.yaml)"
  value       = stackit_ske_kubeconfig.this.kube_config
  sensitive   = true
}

output "next_steps" {
  description = "Befehle für die Live-Demo nach terraform apply"
  value       = <<-EOT
    1. export KUBECONFIG=$(pwd)/kubeconfig.yaml
       terraform output -raw kubeconfig_raw > kubeconfig.yaml
    2. ArgoCD Initial-Passwort auslesen:
       kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath="{.data.password}" | base64 -d; echo
    3. ArgoCD UI öffnen:
       kubectl port-forward svc/argocd-server -n argocd 8080:80
    4. Demo-Application deployen:
       kubectl apply -f ../argocd/application.yaml
  EOT
}
