terraform {
  required_version = ">= 1.6.0"

  required_providers {
    stackit = {
      source  = "stackitcloud/stackit"
      version = "~> 0.40"
    }
    helm = {
      source  = "hashicorp/helm"
      version = "~> 2.16"
    }
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.33"
    }
  }
}

provider "stackit" {
  default_region = var.region
  # Authentifizierung über Umgebungsvariable:
  # export STACKIT_SERVICE_ACCOUNT_KEY_PATH=~/stackit-sa-key.json
}

provider "kubernetes" {
  host                   = yamldecode(stackit_ske_kubeconfig.this.kube_config).clusters[0].cluster.server
  client_certificate     = base64decode(yamldecode(stackit_ske_kubeconfig.this.kube_config).users[0].user.client-certificate-data)
  client_key             = base64decode(yamldecode(stackit_ske_kubeconfig.this.kube_config).users[0].user.client-key-data)
  cluster_ca_certificate = base64decode(yamldecode(stackit_ske_kubeconfig.this.kube_config).clusters[0].cluster.certificate-authority-data)
}

provider "helm" {
  kubernetes {
    host                   = yamldecode(stackit_ske_kubeconfig.this.kube_config).clusters[0].cluster.server
    client_certificate     = base64decode(yamldecode(stackit_ske_kubeconfig.this.kube_config).users[0].user.client-certificate-data)
    client_key             = base64decode(yamldecode(stackit_ske_kubeconfig.this.kube_config).users[0].user.client-key-data)
    cluster_ca_certificate = base64decode(yamldecode(stackit_ske_kubeconfig.this.kube_config).clusters[0].cluster.certificate-authority-data)
  }
}
