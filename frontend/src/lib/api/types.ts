// Tipe bersama yang mencerminkan kontrak API di docs/api.md.

export type FieldError = {
  field: string;
  message: string;
};

export type ApiErrorBody = {
  error: {
    code: string;
    message: string;
    details?: FieldError[];
  };
  request_id?: string;
};

export type PageMeta = {
  page: number;
  page_size: number;
  total: number;
};

export type Paginated<T> = {
  data: T[];
  meta: PageMeta;
};

export type DataEnvelope<T> = {
  data: T;
};
