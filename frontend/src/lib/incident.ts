import type { Post } from "@/types";
import type { SampleIncident } from "@/data/sample-incidents";

export function toIncident(post: Post): SampleIncident {
  return {
    id: post.id,
    slug: post.slug,
    title: post.title,
    summary: post.summary,
    content: post.content,
    category: post.categorySlug || post.category,
    severity: post.severity,
    location: post.location,
    coordinates: post.coordinates,
    timestamp: new Date(post.timestamp),
    imageUrl: post.imageUrl,
    isBreaking: post.isBreaking,
    isLive: post.isLive,
    views: post.views,
    comments: post.comments,
    timeline: post.timeline,
    author: post.author,
  };
}
