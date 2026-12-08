# Demo 009: STACKIT SKE + Terraform + ArgoCD

Diese Demo zeigt das Zusammenspiel von **Infrastructure as Code (Terraform auf STACKIT)** und **GitOps (ArgoCD auf Kubernetes)**.

## Architektur

1. **Terraform (`terraform/`)** provisioniert auf STACKIT:
   - Managed Kubernetes Cluster (`stackit_ske_cluster`) in `eu01`
   - Abruf der Kubeconfig (`stackit_ske_kubeconfig`)
   - Bootstrap von ArgoCD via Helm (`helm_release.argocd`)
2. **ArgoCD (`argocd/application.yaml`)** überwacht den Ordner `009/k8s/` und synchronisiert automatisch `ConfigMap`, `Deployment` und `Service`.

---

## Voraussetzungen

- Terraform >= 1.6
- `kubectl` & optional `argocd` CLI
- STACKIT Projekt + Service Account Key (JSON)

---

## Schritt-für-Schritt-Anleitung

### 1. STACKIT Credentials setzen
```bash
export STACKIT_SERVICE_ACCOUNT_KEY_PATH=~/stackit-sa-key.json
cd 009/terraform
cp terraform.tfvars.example terraform.tfvars
# project_id in terraform.tfvars eintragen!
```

### 2. SKE-Cluster & ArgoCD provisionieren
```bash
terraform init
terraform apply
```

Kubeconfig exportieren:
```bash
terraform output -raw kubeconfig_raw > kubeconfig.yaml
export KUBECONFIG=$(pwd)/kubeconfig.yaml
kubectl get nodes
```

### 3. ArgoCD UI öffnen
Initial-Passwort für User `admin` auslesen:
```bash
kubectl -n argocd get secret argocd-initial-admin-secret \
  -o jsonpath="{.data.password}" | base64 -d; echo
```

Port-Forward starten und http://localhost:8080 öffnen:
```bash
kubectl port-forward svc/argocd-server -n argocd 8080:80
```

### 4. GitOps Application deployen
```bash
kubectl apply -f ../argocd/application.yaml
kubectl -n demo-app get pods
```

Demo-App im Browser ansehen (neues Terminal, `KUBECONFIG` wieder setzen):
```bash
export KUBECONFIG=$(pwd)/009/terraform/kubeconfig.yaml
kubectl port-forward svc/demo-app -n demo-app 9898:80
# -> http://localhost:9898
```

### 5. Live-Experimente für die Vorlesung
- **Self-Heal testen:**
  ```bash
  kubectl -n demo-app scale deployment/demo-app --replicas=1
  # In der ArgoCD UI beobachten: OutOfSync -> Auto-Sync -> zurück auf 2 Replicas!
  ```
- **Prune testen:** Eine Ressource in `k8s/` entfernen, committen & pushen -> ArgoCD löscht sie automatisch.
- **GitOps-Rollout:** `replicas: 3` oder `PODINFO_UI_MESSAGE` in `k8s/` ändern, pushen -> ArgoCD rollt automatisch aus.

### 6. Aufräumen
```bash
kubectl delete -f ../argocd/application.yaml
terraform destroy
```
