# k8s-time-based-scaler

A lightweight Kubernetes operator for scheduled Deployment scaling. Define a daily UTC time window, choose a target replica count, and let the controller periodically update the Deployments you specify.

## Installation

To get started with this project, follow these steps:

1. Initialize the Go module:

go mod init github.com/muhammadehmed123/k8s-time-based-scaler

2. Initialize the Operator SDK:

operator-sdk init --plugins go/v3 --domain soumyadip.k8s --owner "Soumyadip Chowdhury" --repo github.com/muhammadehmed123/k8s-time-based-scaler


3. Create the API definition:

operator-sdk create api --kind Scaler --group api --version v1alpha1


4. Generate the required manifests:

make manifests

5. Apply the CRD (Custom Resource Definition):

kubectl apply -f config/crd/bases/api.soumyadip.k8s_scalers.yaml

## Usage

Once the installation is complete, you can start using the Pod Scheduler. Here are a few example commands to interact with it:

- List all the available CRDs:

kubectl get crd

- Create a deployment using the Pod Scheduler:

kubectl create deploy nginx --image=nginx

- Delete a deployment:

kubectl delete deployment nginx


The sample Scaler sets the listed Deployment to 10 replicas between 03:00 and 20:00 UTC. Outside that window, this controller does not change the replica count.

## Contributing

Contributions to this project are welcome! If you encounter any issues, have feature requests, or want to contribute improvements, please open an issue or submit a pull request on the [GitHub repository](https://github.com/muhammadehmed123/k8s-time-based-scaler).