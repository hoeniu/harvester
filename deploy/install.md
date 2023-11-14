## 安装说明
1. 安装rancher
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
2. 安装harvester
```bash
helm install harvester ./harvester --namespace harvester-system \
--set harvester-node-disk-manager.enabled=true \
--set harvester-network-controller.enabled=true \
--set harvester-load-balancer.enabled=true \
--set kube-vip.enabled=true \
```
3. 安装网络插件
```bash
bash kube-ovn-1.0-install.sh
```