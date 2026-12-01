import IconCluster from './IconCluster.vue'
import IconConfigMap from './IconConfigMap.vue'
import IconContainer from './IconContainer.vue'
import IconCronJob from './IconCronJob.vue'
import IconDaemonSet from './IconDaemonSet.vue'
import IconDeployment from './IconDeployment.vue'
import IconGateway from './IconGateway.vue'
import IconHTTPRoute from './IconHTTPRoute.vue'
import IconIngress from './IconIngress.vue'
import IconJob from './IconJob.vue'
import IconLimitRange from './IconLimitRange.vue'
import IconNamespace from './IconNamespace.vue'
import IconNode from './IconNode.vue'
import IconPod from './IconPod.vue'
import IconPV from './IconPV.vue'
import IconPVC from './IconPVC.vue'
import IconReferenceGrant from './IconReferenceGrant.vue'
import IconResourceQuota from './IconResourceQuota.vue'
import IconRole from './IconRole.vue'
import IconRoleBinding from './IconRoleBinding.vue'
import IconSecret from './IconSecret.vue'
import IconService from './IconService.vue'
import IconServiceAccount from './IconServiceAccount.vue'
import IconStatefulSet from './IconStatefulSet.vue'
import IconStorageClass from './IconStorageClass.vue'

export const k8sIcons = {
  cluster: IconCluster,
  configmaps: IconConfigMap,
  container: IconContainer,
  cronjobs: IconCronJob,
  daemonsets: IconDaemonSet,
  deployments: IconDeployment,
  gateways: IconGateway,
  httproutes: IconHTTPRoute,
  ingresses: IconIngress,
  jobs: IconJob,
  limitranges: IconLimitRange,
  namespace: IconNamespace,
  node: IconNode,
  persistentvolumes: IconPV,
  persistentvolumeclaims: IconPVC,
  pods: IconPod,
  referencegrants: IconReferenceGrant,
  resourcequotas: IconResourceQuota,
  roles: IconRole,
  clusterroles: IconRole,
  rolebindings: IconRoleBinding,
  clusterrolebindings: IconRoleBinding,
  secrets: IconSecret,
  services: IconService,
  serviceaccounts: IconServiceAccount,
  statefulsets: IconStatefulSet,
  storageclasses: IconStorageClass,
}

export function getK8sIcon(type) {
  return k8sIcons[type] || IconPod
}
