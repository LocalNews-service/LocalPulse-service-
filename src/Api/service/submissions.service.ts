import type { SubmissionFormData } from "@/lib/validate/cms/user/submission.schema";
import { apiFetch, authHeaders, parseJson } from "./apiClient";

export interface SubmissionDto {
  id: string;
  status: string;
  statusCode: string;
  date: string;
  time: string;
  locationName: string;
  description: string;
  name: string;
  email: string;
  phone: string;
  lat: number;
  lng: number;
  images: string[];
  articleLink?: string;
  rejectionNote?: string;
  userId?: string;
  createdAt?: string;
}

export async function createSubmission(
  token: string,
  data: SubmissionFormData,
  images: string[]
) {
  const response = await apiFetch("/api/submissions", {
    method: "POST",
    headers: authHeaders(token),
    body: JSON.stringify({ ...data, images }),
  });
  return parseJson<SubmissionDto>(response);
}

export async function fetchMySubmissions(token: string) {
  const response = await apiFetch("/api/submissions/mine", {
    headers: authHeaders(token),
  });
  return parseJson<SubmissionDto[]>(response);
}

export async function fetchSubmission(token: string, id: string) {
  const response = await apiFetch(`/api/submissions/${id}`, {
    headers: authHeaders(token),
  });
  return parseJson<SubmissionDto>(response);
}
