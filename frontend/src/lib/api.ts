export class ApiError extends Error {
  status: number;
  fields: Record<string, string[]>;

  constructor(status: number, message: string, fields: Record<string, string[]> = {}) {
    super(message);
    this.status = status;
    this.fields = fields;
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    credentials: 'same-origin',
    headers: {
      Accept: 'application/json',
      ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}),
    },
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });

  if (res.status === 204) {
    return undefined as T;
  }

  const text = await res.text();
  let data: any = {};
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = { message: text };
    }
  }

  if (!res.ok) {
    const fields: Record<string, string[]> = {};
    if (Array.isArray(data?.errors)) {
      for (const item of data.errors) {
        if (item?.field) {
          fields[item.field] = item.messages || [item.message || 'Tidak valid'];
        }
      }
    } else if (data?.errors && typeof data.errors === 'object') {
      Object.assign(fields, data.errors);
    }

    const firstFieldMsg = Object.values(fields).flat()[0];
    const message = firstFieldMsg || data?.message || `Terjadi kesalahan (${res.status})`;
    throw new ApiError(res.status, message, fields);
  }

  return data as T;
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body),
  put: <T>(path: string, body?: unknown) => request<T>('PUT', path, body),
  del: <T>(path: string) => request<T>('DELETE', path),
  upload: async <T>(path: string, file: File): Promise<T> => {
    const fd = new FormData();
    fd.append('file', file);
    const res = await fetch(path, { method: 'POST', credentials: 'same-origin', body: fd });
    const text = await res.text();
    let data: any = {};
    if (text) {
      try {
        data = JSON.parse(text);
      } catch {
        data = { message: text };
      }
    }
    if (!res.ok) {
      throw new ApiError(res.status, data?.message || 'Gagal mengunggah gambar.');
    }
    return data as T;
  },
};

export interface User {
  id: number;
  name: string;
  email: string;
  role: string;
  branch_id: number | null;
}

export interface Branch {
  id: number;
  code: string;
  name: string;
  city: string;
  province: string;
  address: string;
  phone: string;
  is_hub: boolean;
  is_active: boolean;
}

export interface ServiceType {
  id: number;
  code: string;
  name: string;
  description: string;
  sla_days_min: number;
  sla_days_max: number;
  volumetric_divisor: number;
  is_active: boolean;
}

export interface CompanySetting {
  id: number;
  company_name: string;
  tagline: string;
  description: string;
  address: string;
  city: string;
  phone: string;
  whatsapp: string;
  email: string;
  website: string;
  npwp: string;
  bank_name: string;
  bank_account_number: string;
  bank_account_holder: string;
  logo_url?: string;
  logo_in_docs?: boolean;
  volumetric_divisor: number;
  resi_prefix: string;
  invoice_prefix: string;
}
