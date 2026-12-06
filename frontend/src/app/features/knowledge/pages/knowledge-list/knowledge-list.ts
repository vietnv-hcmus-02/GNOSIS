import { Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormControl, ReactiveFormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { debounceTime, distinctUntilChanged } from 'rxjs';
import { KnowledgePage } from '../../models/knowledge';
import { KnowledgeService } from '../../services/knowledge.service';

@Component({
  selector: 'app-knowledge-list',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink],
  templateUrl: './knowledge-list.html',
  styleUrl: './knowledge-list.scss',
})
export class KnowledgeList {
  private readonly knowledgeService = inject(KnowledgeService);
  private readonly destroyRef = inject(DestroyRef);

  readonly search = new FormControl('', { nonNullable: true });
  readonly page = signal(1);
  readonly pageSize = signal(20);
  readonly loading = signal(true);
  readonly error = signal<string | null>(null);
  readonly result = signal<KnowledgePage | null>(null);

  constructor() {
    this.load();
    this.search.valueChanges
      .pipe(debounceTime(300), distinctUntilChanged(), takeUntilDestroyed(this.destroyRef))
      .subscribe(() => {
        this.page.set(1);
        this.load();
      });
  }

  load(): void {
    this.loading.set(true);
    this.error.set(null);
    this.knowledgeService
      .list(this.search.value, this.page(), this.pageSize())
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (result) => {
          this.result.set(result);
          this.loading.set(false);
        },
        error: () => {
          this.error.set('Unable to load knowledge.');
          this.loading.set(false);
        },
      });
  }

  changePage(nextPage: number): void {
    if (nextPage < 1) return;
    if (this.result() && nextPage > this.result()!.totalPages) return;
    this.page.set(nextPage);
    this.load();
  }
}
