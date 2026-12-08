variable "project_id" {
  description = "STACKIT Project UUID"
  type        = string
}

variable "region" {
  description = "STACKIT Region (z.B. eu01)"
  type        = string
  default     = "eu01"
}

variable "cluster_name" {
  description = "Name des SKE-Clusters"
  type        = string
  default     = "hft-cc-demo"
}

variable "kubernetes_version" {
  description = "Unterstützte Kubernetes-Version auf SKE"
  type        = string
  default     = "1.36"
}

variable "node_machine_type" {
  description = "STACKIT VM-Flavor für Worker Nodes"
  type        = string
  default     = "c2i.2"
}
