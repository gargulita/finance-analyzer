terraform {
  required_version = ">= 1.5"
}

resource "terraform_data" "cluster" {
  triggers_replace = filesha256("kind.yaml")

  provisioner "local-exec" {
    command = "kind create cluster --config kind.yaml --name finance --kubeconfig .kubeconfig --wait 180s"
  }

  provisioner "local-exec" {
    command = "kubectl --kubeconfig .kubeconfig label node finance-worker node-role.kubernetes.io/worker=worker --overwrite"
  }

  provisioner "local-exec" {
    when    = destroy
    command = "kind delete cluster --name finance --kubeconfig .kubeconfig"
  }
}

output "cluster" {
  value = "kind-finance"
}

