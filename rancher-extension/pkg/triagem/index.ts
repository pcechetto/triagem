import { ActionLocation, IPlugin } from '@shell/core/types';
import { PAGES, ROUTE, targetOf } from './target';
import { texts } from './text';
import Triagem from './Triagem.vue';

export default function(plugin: IPlugin): void {
  const t = texts(navigator.language);

  // Rancher asks to reload the page until this is the version that is installed.
  plugin.metadata = { ...require('./package.json'), version: process.env.VUE_APP_VERSION };

  // The page, in the menu of each cluster.
  plugin.addRoute('c-cluster', {
    name:      ROUTE,
    path:      '/c/:cluster/explorer/triagem',
    component: Triagem,
    meta:      { product: 'explorer' },
  } as any);
  plugin.addProduct({
    init($extension: any, store: any) {
      const { virtualType, basicType } = $extension.DSL(store, 'explorer');

      virtualType({
        name:       'triagem',
        label:      t.menu,
        icon:       'search',
        namespaced: false,
        weight:     98,
        route:      { name: ROUTE },
        exact:      true,
      });
      basicType(['triagem']);
    }
  } as any);

  // The menu of a pod, a Deployment or a node opens the page, which collects right away.
  plugin.addAction(ActionLocation.TABLE, { resource: PAGES }, {
    label:   t.action,
    icon:    'icon-search',
    enabled: (resource: any) => !!targetOf(resource),
    invoke(_: any, resources: any[]) {
      const resource = resources[0];
      const target = targetOf(resource);

      if (target) {
        resource.currentRouter().push({
          name:   ROUTE,
          params: { cluster: resource.$rootGetters['clusterId'] },
          query:  { ...target },
        });
      }
    },
  });
}
