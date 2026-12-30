import type { components } from "@/lib/api/schema";
import { genericAuthError } from "@/lib/copy";
import { publicApiBaseUrl } from "@/lib/publicApiBaseUrl";

export type User = components["schemas"]["User"];
export type MeProfile = components["schemas"]["MeProfile"];
export type PublicProfile = components["schemas"]["PublicProfile"];
export type PatchProfileRequest = components["schemas"]["PatchProfileRequest"];
export type RegisterRequest = components["schemas"]["RegisterRequest"];
export type LoginRequest = components["schemas"]["LoginRequest"];
export type VerifyEmailRequest = components["schemas"]["VerifyEmailRequest"];
export type ForgotPasswordRequest = components["schemas"]["ForgotPasswordRequest"];
export type ResetPasswordRequest = components["schemas"]["ResetPasswordRequest"];
export type ChangePasswordRequest = components["schemas"]["ChangePasswordRequest"];
export type ErrorEnvelope = components["schemas"]["ErrorEnvelope"];
export type Relationship = components["schemas"]["Relationship"];
export type FriendRequest = components["schemas"]["FriendRequest"];
export type FriendList = components["schemas"]["FriendList"];
export type FriendListItem = components["schemas"]["FriendListItem"];
export type FriendRequestList = components["schemas"]["FriendRequestList"];
export type BlockedList = components["schemas"]["BlockedList"];
export type BlockedUser = components["schemas"]["BlockedUser"];
export type Post = components["schemas"]["Post"];
export type LikeState = components["schemas"]["LikeState"];
export type Comment = components["schemas"]["Comment"];
export type CommentPage = components["schemas"]["CommentList"];
export type CreateCommentRequest = components["schemas"]["CreateCommentRequest"];
export type PatchCommentRequest = components["schemas"]["PatchCommentRequest"];
export type Notification = components["schemas"]["Notification"];
export type NotificationPage = components["schemas"]["NotificationList"];
export type UnreadCount = components["schemas"]["UnreadCount"];
export type PostList = components["schemas"]["PostList"];
export type PostPrivacy = components["schemas"]["PostPrivacy"];
export type PostPhoto = components["schemas"]["PostPhoto"];
export type CreatePostRequest = components["schemas"]["CreatePostRequest"];
export type PatchPostRequest = components["schemas"]["PatchPostRequest"];

export async function apiFetch(
  path: string,
  init: RequestInit = {},
): Promise<Response> {
  const headers = new Headers(init.headers);
  headers.set("Accept", "application/json");
  const isFormData =
    typeof FormData !== "undefined" && init.body instanceof FormData;
  if (
    init.body !== undefined &&
    !headers.has("Content-Type") &&
    !isFormData
  ) {
    headers.set("Content-Type", "application/json");
  }
  return fetch(`${publicApiBaseUrl()}${path}`, {
    ...init,
    headers,
    credentials: "include",
  });
}

export async function readErrorMessage(res: Response): Promise<string> {
  try {
    const body = (await res.json()) as ErrorEnvelope;
    if (body.error?.message) {
      return body.error.message;
    }
  } catch {
    // Fall through to the generic copy.
  }
  return genericAuthError;
}

export async function fetchCurrentUser(): Promise<User | null> {
  const res = await apiFetch("/v1/auth/me");
  if (res.status === 401) {
    return null;
  }
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as User;
}

export async function fetchMyProfile(): Promise<MeProfile | null> {
  const res = await apiFetch("/v1/me/profile");
  if (res.status === 401) {
    return null;
  }
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as MeProfile;
}

export async function fetchPublicProfile(
  username: string,
  init: RequestInit = {},
): Promise<PublicProfile | null> {
  const res = await apiFetch(`/v1/users/${encodeURIComponent(username)}`, init);
  if (res.status === 404) {
    return null;
  }
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as PublicProfile;
}

export async function patchMyProfile(
  body: PatchProfileRequest,
): Promise<MeProfile> {
  const res = await apiFetch("/v1/me/profile", {
    method: "PATCH",
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as MeProfile;
}

export async function uploadProfileImage(
  kind: "avatar" | "cover",
  file: File,
): Promise<MeProfile> {
  const data = new FormData();
  data.append("file", file);
  const res = await apiFetch(`/v1/me/profile/${kind}`, {
    method: "POST",
    body: data,
  });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as MeProfile;
}

export async function deleteProfileImage(
  kind: "avatar" | "cover",
): Promise<MeProfile> {
  const res = await apiFetch(`/v1/me/profile/${kind}`, { method: "DELETE" });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as MeProfile;
}

export async function fetchRelationship(
  username: string,
): Promise<Relationship | null> {
  const res = await apiFetch(
    `/v1/users/${encodeURIComponent(username)}/relationship`,
  );
  if (res.status === 401 || res.status === 404) {
    return null;
  }
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as Relationship;
}

export async function sendFriendRequest(username: string): Promise<FriendRequest> {
  const res = await apiFetch("/v1/friend-requests", {
    method: "POST",
    body: JSON.stringify({ username }),
  });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as FriendRequest;
}

export async function acceptFriendRequest(id: string): Promise<FriendRequest> {
  return mutateFriendRequest(id, "accept");
}

export async function declineFriendRequest(id: string): Promise<FriendRequest> {
  return mutateFriendRequest(id, "decline");
}

export async function cancelFriendRequest(id: string): Promise<FriendRequest> {
  return mutateFriendRequest(id, "cancel");
}

async function mutateFriendRequest(
  id: string,
  action: "accept" | "decline" | "cancel",
): Promise<FriendRequest> {
  const res = await apiFetch(`/v1/friend-requests/${encodeURIComponent(id)}/${action}`, {
    method: "POST",
  });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as FriendRequest;
}

export async function unfriendUser(userId: string): Promise<void> {
  const res = await apiFetch(`/v1/friends/${encodeURIComponent(userId)}`, {
    method: "DELETE",
  });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
}

export async function fetchMyFriends(cursor?: string): Promise<FriendList> {
  const query = new URLSearchParams();
  if (cursor) {
    query.set("cursor", cursor);
  }
  const suffix = query.size > 0 ? `?${query.toString()}` : "";
  const res = await apiFetch(`/v1/friends${suffix}`);
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as FriendList;
}

export async function fetchFriendRequests(
  box: "incoming" | "outgoing",
  cursor?: string,
): Promise<FriendRequestList> {
  const query = new URLSearchParams({ box });
  if (cursor) {
    query.set("cursor", cursor);
  }
  const res = await apiFetch(`/v1/friend-requests?${query.toString()}`);
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as FriendRequestList;
}

export async function fetchUserFriends(
  username: string,
  cursor?: string,
): Promise<FriendList> {
  const query = new URLSearchParams();
  if (cursor) {
    query.set("cursor", cursor);
  }
  const suffix = query.size > 0 ? `?${query.toString()}` : "";
  const res = await apiFetch(
    `/v1/users/${encodeURIComponent(username)}/friends${suffix}`,
  );
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as FriendList;
}

export async function fetchBlocks(cursor?: string): Promise<BlockedList> {
  const query = new URLSearchParams();
  if (cursor) {
    query.set("cursor", cursor);
  }
  const suffix = query.size > 0 ? `?${query.toString()}` : "";
  const res = await apiFetch(`/v1/blocks${suffix}`);
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as BlockedList;
}

export async function blockUser(username: string): Promise<void> {
  const res = await apiFetch("/v1/blocks", {
    method: "POST",
    body: JSON.stringify({ username }),
  });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
}

export async function unblockUser(userId: string): Promise<void> {
  const res = await apiFetch(`/v1/blocks/${encodeURIComponent(userId)}`, {
    method: "DELETE",
  });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
}

/** Posts by `username` that the viewer may see. null: the user is not found. */
export async function fetchUserPosts(
  username: string,
  cursor?: string,
): Promise<PostList | null> {
  const query = new URLSearchParams();
  if (cursor) {
    query.set("cursor", cursor);
  }
  const suffix = query.size > 0 ? `?${query.toString()}` : "";
  const res = await apiFetch(
    `/v1/users/${encodeURIComponent(username)}/posts${suffix}`,
  );
  if (res.status === 404) {
    return null;
  }
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as PostList;
}

/** One page of the signed-in user's home feed. */
export async function fetchFeed(cursor?: string): Promise<PostList> {
  const query = cursor ? `?${new URLSearchParams({ cursor }).toString()}` : "";
  const res = await apiFetch(`/v1/feed${query}`);
  if (!res.ok) {
    throw await readApiError(res);
  }
  return (await res.json()) as PostList;
}

export async function createPost(body: CreatePostRequest): Promise<Post> {
  const res = await apiFetch("/v1/posts", {
    method: "POST",
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as Post;
}

export async function updatePost(id: string, body: PatchPostRequest): Promise<Post> {
  const res = await apiFetch(`/v1/posts/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
  return (await res.json()) as Post;
}

export async function deletePost(id: string): Promise<void> {
  const res = await apiFetch(`/v1/posts/${encodeURIComponent(id)}`, {
    method: "DELETE",
  });
  if (!res.ok) {
    throw new Error(await readErrorMessage(res));
  }
}

/** Likes a post, or takes the like back. Returns the post's likes afterwards. */
export async function setPostLiked(id: string, liked: boolean): Promise<LikeState> {
  const res = await apiFetch(`/v1/posts/${encodeURIComponent(id)}/like`, {
    method: liked ? "PUT" : "DELETE",
  });
  if (!res.ok) {
    throw await readApiError(res);
  }
  return (await res.json()) as LikeState;
}

/** One page of a post's comments, newest first. */
export async function fetchComments(postId: string, cursor?: string): Promise<CommentPage> {
  const query = cursor ? `?${new URLSearchParams({ cursor }).toString()}` : "";
  const res = await apiFetch(`/v1/posts/${encodeURIComponent(postId)}/comments${query}`);
  if (!res.ok) {
    throw await readApiError(res);
  }
  return (await res.json()) as CommentPage;
}

/** More replies to a comment, oldest first. */
export async function fetchReplies(commentId: string, cursor: string): Promise<CommentPage> {
  const query = new URLSearchParams({ cursor }).toString();
  const res = await apiFetch(`/v1/comments/${encodeURIComponent(commentId)}/replies?${query}`);
  if (!res.ok) {
    throw await readApiError(res);
  }
  return (await res.json()) as CommentPage;
}

/** Comments on a post, or replies when `parentId` is set. */
export async function createComment(postId: string, body: CreateCommentRequest): Promise<Comment> {
  const res = await apiFetch(`/v1/posts/${encodeURIComponent(postId)}/comments`, {
    method: "POST",
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    throw await readApiError(res);
  }
  return (await res.json()) as Comment;
}

/** Edits a comment. The result leaves out its replies. */
export async function updateComment(id: string, body: PatchCommentRequest): Promise<Comment> {
  const res = await apiFetch(`/v1/comments/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    throw await readApiError(res);
  }
  return (await res.json()) as Comment;
}

/** Deletes a comment. One that is already gone is fine. */
export async function deleteComment(id: string): Promise<void> {
  const res = await apiFetch(`/v1/comments/${encodeURIComponent(id)}`, { method: "DELETE" });
  if (!res.ok && res.status !== 404) {
    throw await readApiError(res);
  }
}

/** One page of the signed-in user's notifications, latest activity first. */
export async function fetchNotifications(cursor?: string): Promise<NotificationPage> {
  const query = cursor ? `?${new URLSearchParams({ cursor }).toString()}` : "";
  const res = await apiFetch(`/v1/notifications${query}`);
  if (!res.ok) {
    throw await readApiError(res);
  }
  return (await res.json()) as NotificationPage;
}

/** How many notifications are unread. It stops at 100. */
export async function fetchUnreadCount(): Promise<number> {
  return readUnreadCount(await apiFetch("/v1/notifications/unread-count"));
}

/** Marks one notification as read. Returns the new unread count. */
export async function markNotificationRead(id: string): Promise<number> {
  return readUnreadCount(
    await apiFetch(`/v1/notifications/${encodeURIComponent(id)}/read`, { method: "POST" }),
  );
}

/** Marks every notification as read. Returns the new unread count. */
export async function markAllNotificationsRead(): Promise<number> {
  return readUnreadCount(await apiFetch("/v1/notifications/read-all", { method: "POST" }));
}

async function readUnreadCount(res: Response): Promise<number> {
  if (!res.ok) {
    throw await readApiError(res);
  }
  return ((await res.json()) as UnreadCount).unreadCount;
}

/** A failed API call with its `error.code`, for callers that react to it. */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string | null;

  constructor(message: string, status: number, code: string | null) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

async function readApiError(res: Response): Promise<ApiError> {
  let message = genericAuthError;
  let code: string | null = null;
  try {
    const body = (await res.json()) as ErrorEnvelope;
    message = body.error?.message || message;
    code = body.error?.code || null;
  } catch {
    // Keep the generic copy.
  }
  return new ApiError(message, res.status, code);
}

/** Uploads one photo for a post that is not written yet. */
export async function uploadPostMedia(file: File): Promise<PostPhoto> {
  const data = new FormData();
  data.append("file", file);
  const res = await apiFetch("/v1/post-media", { method: "POST", body: data });
  if (!res.ok) {
    throw await readApiError(res);
  }
  return (await res.json()) as PostPhoto;
}

/** Removes an uploaded photo from a draft. A photo already gone is fine. */
export async function deletePostMedia(id: string): Promise<void> {
  const res = await apiFetch(`/v1/post-media/${encodeURIComponent(id)}`, {
    method: "DELETE",
  });
  if (!res.ok && res.status !== 404) {
    throw await readApiError(res);
  }
}
