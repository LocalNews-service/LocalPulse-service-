import { request } from "./client";
import type { PostPayload } from "./editor.api";
import type { Post } from "@/types";

export function publishSubmissionPost(
  token: string,
  submissionId: string,
  payload: PostPayload,
): Promise<Post> {
  return request<Post>(`/editor/posts/submissions/${encodeURIComponent(submissionId)}/publish`, {
    method: "POST",
    body: payload,
    token,
  });
}
