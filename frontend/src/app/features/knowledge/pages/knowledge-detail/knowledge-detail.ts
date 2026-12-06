import { Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { MarkdownComponent } from 'ngx-markdown';
import { Knowledge } from '../../models/knowledge';
import { KnowledgeService } from '../../services/knowledge.service';

@Component({
  selector: 'app-knowledge-detail',
  standalone: true,
  imports: [MarkdownComponent, RouterLink],
  templateUrl: './knowledge-detail.html',
  styleUrl: './knowledge-detail.scss',
})
export class KnowledgeDetail {
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly knowledgeService = inject(KnowledgeService);
  private readonly destroyRef = inject(DestroyRef);

  readonly knowledge = signal<Knowledge | null>(null);
  readonly loading = signal(true);
  readonly error = signal<string | null>(null);
  readonly deleting = signal(false);

  constructor() {
    const id = this.route.snapshot.paramMap.get('id');
    if (!id) {
      this.error.set('Knowledge ID is missing.');
      this.loading.set(false);
      return;
    }
    this.knowledgeService.get(id)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (knowledge) => {
          this.knowledge.set(knowledge);
          this.loading.set(false);
          if (!knowledge) this.error.set('Knowledge node not found.');
        },
        error: () => {
          this.error.set('Unable to load knowledge.');
          this.loading.set(false);
        },
      });
  }

  delete(): void {
    const knowledge = this.knowledge();
    if (!knowledge || !window.confirm(`Delete "${knowledge.title}"?`)) return;
    this.deleting.set(true);
    this.knowledgeService.delete(knowledge.id)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => void this.router.navigate(['/knowledge']),
        error: () => {
          this.error.set('Unable to delete knowledge.');
          this.deleting.set(false);
        },
      });
  }
}
