import { Routes } from '@angular/router';

export const routes: Routes = [
  { path: '', pathMatch: 'full', redirectTo: 'knowledge' },
  {
    path: 'knowledge',
    loadComponent: () =>
      import('./features/knowledge/pages/knowledge-list/knowledge-list').then(
        (m) => m.KnowledgeList,
      ),
  },
  {
    path: 'knowledge/new',
    loadComponent: () =>
      import('./features/knowledge/pages/knowledge-editor/knowledge-editor').then(
        (m) => m.KnowledgeEditor,
      ),
  },
  {
    path: 'knowledge/:id/edit',
    loadComponent: () =>
      import('./features/knowledge/pages/knowledge-editor/knowledge-editor').then(
        (m) => m.KnowledgeEditor,
      ),
  },
  {
    path: 'knowledge/:id',
    loadComponent: () =>
      import('./features/knowledge/pages/knowledge-detail/knowledge-detail').then(
        (m) => m.KnowledgeDetail,
      ),
  },
];
