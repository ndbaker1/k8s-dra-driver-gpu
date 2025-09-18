## Building Images

```bash
export REGISTRY=
export VERSION=dev

make -f deployments/container/Makefile build
docker push $REGISTRY/k8s-dra-driver-gpu:$VERSION

helm upgrade -i --create-namespace --namespace nvidia nvidia-dra-driver-gpu deployments/helm/nvidia-dra-driver-gpu \
   --set image.repository=$REGISTRY/k8s-dra-driver-gpu \
   --set image.tag=$VERSION \
   --set image.pullPolicy=Always \
   --set resources.gpus.enabled=false

kubectl rollout restart daemonset -n nvidia nvidia-dra-driver-gpu-kubelet-plugin
kubectl rollout restart deployment -n nvidia nvidia-dra-driver-gpu-controller
```

### Monitoring

```
kubectl -n nvidia log -l nvidia-dra-driver-gpu-component=kubelet-plugin -f
kubectl -n nvidia log -l nvidia-dra-driver-gpu-component=controller -f

kubectl -n nvidia get pods -w -l nvidia-dra-driver-gpu-component=controller

kubectl get computedomains -A
kubectl get resourceslices -A
kubectl get resourceclaims -A
```
