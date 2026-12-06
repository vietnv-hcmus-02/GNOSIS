import { Component, DestroyRef, HostListener, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { MarkdownComponent } from 'ngx-markdown';
import { KnowledgeService } from '../../services/knowledge.service';

@Component({
  selector: 'app-knowledge-editor',
  standalone: true,
  imports: [ReactiveFormsModule, MarkdownComponent, RouterLink],
  templateUrl: './knowledge-editor.html',
  styleUrl: './knowledge-editor.scss',
})
export class KnowledgeEditor {
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly knowledgeService = inject(KnowledgeService);
  private readonly destroyRef = inject(DestroyRef);

  readonly id = this.route.snapshot.paramMap.get('id');
  readonly saving = signal(false);
  readonly loading = signal(Boolean(this.id));
  readonly error = signal<string | null>(null);

  readonly form = new FormGroup({
    title: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(255)],
    }),
    summary: new FormControl('', { nonNullable: true }),
    content: new FormControl('', { nonNullable: true }),
  });

  constructor() {
    if (this.id) {
      this.knowledgeService.get(this.id)
        .pipe(takeUntilDestroyed(this.destroyRef))
        .subscribe({
          next: (knowledge) => {
            if (!knowledge) {
              this.error.set('Knowledge node not found.');
            } else {
              this.form.patchValue({
                title: knowledge.title,
                summary: knowledge.summary ?? '',
                content: knowledge.content,
              });
              this.form.markAsPristine();
            }
            this.loading.set(false);
          },
          error: () => {
            this.error.set('Unable to load knowledge.');
            this.loading.set(false);
          },
        });
    }
  }

  save(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    const value = this.form.getRawValue();
    const summary = value.summary.trim() ? value.summary.trim() : null;
    const input = { title: value.title.trim(), summary, content: value.content };
    this.saving.set(true);
    this.error.set(null);
    const request = this.id
      ? this.knowledgeService.update(this.id, input)
      : this.knowledgeService.create(input);
    request.pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (knowledge) => {
        this.form.markAsPristine();
        void this.router.navigate(['/knowledge', knowledge.id]);
      },
      error: () => {
        this.error.set('Unable to save knowledge.');
        this.saving.set(false);
      },
    });
  }

  cancel(): void {
    if (this.form.dirty && !window.confirm('Discard unsaved changes?')) return;
    void this.router.navigate(this.id ? ['/knowledge', this.id] : ['/knowledge']);
  }

  @HostListener('window:beforeunload', ['$event'])
  beforeUnload(event: BeforeUnloadEvent): void {
    if (this.form.dirty) event.preventDefault();
  }
}
