import { Injectable, inject } from '@angular/core';
import { Apollo, gql } from 'apollo-angular';
import { map, Observable } from 'rxjs';
import { Knowledge, KnowledgePage } from '../models/knowledge';

const GET_KNOWLEDGE = gql`
  query GetKnowledge($id: ID!) {
    knowledge(id: $id) {
      id title summary content createdAt updatedAt
    }
  }
`;

const LIST_KNOWLEDGE = gql`
  query GetKnowledgeList($keyword: String, $page: Int, $pageSize: Int, $sortOrder: SortOrder) {
    knowledgeList(keyword: $keyword, page: $page, pageSize: $pageSize, sortOrder: $sortOrder) {
      items { id title summary content createdAt updatedAt }
      totalItems page pageSize totalPages
    }
  }
`;

const CREATE_KNOWLEDGE = gql`
  mutation CreateKnowledge($input: CreateKnowledgeInput!) {
    createKnowledge(input: $input) {
      id title summary content createdAt updatedAt
    }
  }
`;

const UPDATE_KNOWLEDGE = gql`
  mutation UpdateKnowledge($id: ID!, $input: UpdateKnowledgeInput!) {
    updateKnowledge(id: $id, input: $input) {
      id title summary content createdAt updatedAt
    }
  }
`;

const DELETE_KNOWLEDGE = gql`
  mutation DeleteKnowledge($id: ID!) {
    deleteKnowledge(id: $id) { deletedId }
  }
`;

export interface KnowledgeInput {
  title: string;
  summary: string | null;
  content: string;
}

@Injectable({ providedIn: 'root' })
export class KnowledgeService {
  private readonly apollo = inject(Apollo);

  get(id: string): Observable<Knowledge | null> {
    return this.apollo.query<{ knowledge: Knowledge | null }>({
      query: GET_KNOWLEDGE,
      variables: { id },
      fetchPolicy: 'network-only',
    }).pipe(map((result) => result.data?.knowledge ?? null));
  }

  list(keyword: string, page: number, pageSize: number): Observable<KnowledgePage> {
    return this.apollo.watchQuery<{ knowledgeList: KnowledgePage }>({
      query: LIST_KNOWLEDGE,
      variables: { keyword: keyword || null, page, pageSize, sortOrder: 'DESC' },
      fetchPolicy: 'network-only',
    }).valueChanges.pipe(map((result) => result.data?.knowledgeList as KnowledgePage));
  }

  create(input: KnowledgeInput): Observable<Knowledge> {
    return this.apollo.mutate<{ createKnowledge: Knowledge }>({
      mutation: CREATE_KNOWLEDGE,
      variables: { input },
      refetchQueries: ['GetKnowledgeList'],
    }).pipe(map((result) => result.data!.createKnowledge));
  }

  update(id: string, input: KnowledgeInput): Observable<Knowledge> {
    return this.apollo.mutate<{ updateKnowledge: Knowledge }>({
      mutation: UPDATE_KNOWLEDGE,
      variables: { id, input },
      refetchQueries: ['GetKnowledgeList'],
    }).pipe(map((result) => result.data!.updateKnowledge));
  }

  delete(id: string): Observable<string> {
    return this.apollo.mutate<{ deleteKnowledge: { deletedId: string } }>({
      mutation: DELETE_KNOWLEDGE,
      variables: { id },
      refetchQueries: ['GetKnowledgeList'],
    }).pipe(map((result) => result.data!.deleteKnowledge.deletedId));
  }
}
