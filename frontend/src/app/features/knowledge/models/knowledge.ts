export interface Knowledge {
  id: string;
  title: string;
  summary: string | null;
  content: string;
  createdAt: string;
  updatedAt: string;
}

export interface KnowledgePage {
  items: Knowledge[];
  totalItems: number;
  page: number;
  pageSize: number;
  totalPages: number;
}
