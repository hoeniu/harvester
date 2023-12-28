## 安装说明
0. 安装网络插件
```bash
bash kube-ovn-1.12-install.sh
```
1. 安装helm-controller
helm install helm-controller ./helm-controller
2. 安装rancher
```bash
helm install rancher rancher-latest/rancher \
--namespace cattle-system \
--set tls=external \
--set rancherImagePullPolicy=IfNotPresent \
--set rancherImage=rancher/rancher \
--set rancherImageTag=v2.6.3-harvester1 \
--set noDefaultAdmin=false \
--set features="multi-cluster-management=false\,multi-cluster-management-agent=false" \
--set useBundledSystemChart=true \
--set bootstrapPassword=admin
```
3. 安装harvester
```bash
helm install harvester ./harvester --namespace harvester-system \
--set harvester-node-disk-manager.enabled=true \
--set harvester-network-controller.enabled=true \
--set harvester-load-balancer.enabled=true \
--set kube-vip.enabled=true \
```
4. kubevirt gpu 资源池划分
kubectl label node <node-name> --overwrite nvidia.com/gpu.workload.config=vm-vgpu

5. 安装kubevirt gpu device plugines

在线方式，需要改镜像nvidia-sandbox-device-plugin-daemonset device-plugin name 镜像
bj-sm-ai-registry.cn-beijing.cr.aliyuncs.com/ai-deploy/device-plugin/k8s-device-plugins:kubeivrt 

helm repo add nvidia https://nvidia.github.io/gpu-operator 

helm install --wait --generate-name \
      -n gpu-operator --create-namespace \
      nvidia/gpu-operator \
      --set sandboxWorkloads.enabled=true

离线方式：
直接使用如下包

