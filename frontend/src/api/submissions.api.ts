import { request } from "./client";
import type { Submission, SubmissionPayload } from "@/types";

export function createSubmission(token: string, payload: SubmissionPayload): Promise<Submission> {
  return request<Submission>("/submissions", { method: "POST", body: payload, token });
}

export function fetchMySubmissions(token: string): Promise<Submission[]> {
  return request<Submission[]>("/submissions/mine", { token });
}

export function fetchSubmission(token: string, id: string): Promise<Submission> {
  return request<Submission>(`/submissions/${encodeURIComponent(id)}`, { token });
}
