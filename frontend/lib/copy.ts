/** English UI copy. Replace with next-intl when Vietnamese is scheduled. */

export const productName = "Friendfold";

export const tagline = "Into the fold of friends.";

export const signInLabel = "Sign in";

export const signOutLabel = "Sign out";

export const signUpLabel = "Sign up";

export const loginHeading = "Sign in to Friendfold";

export const signupHeading = "Create your Friendfold account";

export const emailLabel = "Email";

export const passwordLabel = "Password";

export const displayNameLabel = "Display name";

export const dateOfBirthLabel = "Date of birth";

export const termsLabel =
  "I agree to the Privacy Policy and Terms of use";

export const submitSignIn = "Sign in";

export const submitSignUp = "Create account";

export const needAccountPrompt = "Need an account?";

export const haveAccountPrompt = "Already have an account?";

export const signedInPrefix = "Signed in as";

export const authLoadingLabel = "Loading account";

export const headerNotConnected = "Not connected";

export const connectionErrorHeading = "Could not connect";

export const connectionErrorBody =
  "We could not reach Friendfold. Check your connection and try again.";

export const profileLoadFailed = "We could not load your profile.";

export const retryLabel = "Retry";

export const signOutFailed =
  "We could not sign you out. You are still signed in. Try again.";

export const genericAuthError = "Something went wrong. Try again.";

export const healthHeading = "API status";

export const healthOk = "OK";

export const healthUnavailable = "API is not ready";

export const healthUnreachable = "API unreachable";

export const homeNavLabel = "Home";

export const mainNavLabel = "Main";

export const accountMenuLabel = "Account";

export const verifyEmailHeading = "Verify your email";

export const verifyEmailWorking = "Verifying your email…";

export const verifyEmailSuccess = "Your email is verified.";

export const verifyEmailMissingToken =
  "This verification link is missing a token. Request a new email from Friendfold.";

export const verifyEmailInvalid =
  "This verification link is invalid or has expired.";

export const unverifiedBannerMessage =
  "Check your email to verify your account.";

export const resendVerificationLabel = "Resend verification email";

export const resendVerificationSent = "We sent a new verification email.";

export const forgotPasswordHeading = "Forgot your password?";

export const forgotPasswordSubmit = "Send reset link";

export const forgotPasswordSent =
  "If that email has a Friendfold account, we sent a reset link.";

export const forgotPasswordLink = "Forgot password?";

export const resetPasswordHeading = "Choose a new password";

export const resetPasswordSubmit = "Reset password";

export const resetPasswordSuccess = "Your password has been reset. Sign in.";

export const resetPasswordMissingToken =
  "This reset link is missing a token. Request a new email from Friendfold.";

export const resetPasswordInvalid =
  "This reset link is invalid or has expired.";

export const newPasswordLabel = "New password";

export const confirmPasswordLabel = "Confirm new password";

export const passwordMismatch = "Passwords do not match.";

export const changePasswordHeading = "Change password";

export const changePasswordSubmit = "Update password";

export const changePasswordSuccess = "Your password has been updated.";

export const changePasswordLink = "Change password";

export const currentPasswordLabel = "Current password";

export const profileNavLabel = "Profile";

export const profilePostsEmpty = "No posts yet.";

export const postsHeading = "Posts";

export const homeHeading = "Home";

export const feedEmpty = "No posts yet. Add friends to see their posts here.";

export const feedFindFriendsLabel = "Go to friends";

export const feedLoadError = "Could not load your feed.";

export const feedMoreError = "Could not load more posts.";

export const feedLoadingLabel = "Loading";

export const feedEndLabel = "You're all caught up";

export const postsLoadError = "Could not load posts.";

export const postEditedLabel = "Edited";

export const postPrivacyLabels = {
  public: "Public",
  friends: "Friends",
  onlyMe: "Only me",
} as const;

export const composerLabel = "Write a post";

export const composerPlaceholder = "What's on your mind?";

export const privacySelectLabel = "Who can see this";

export const postSubmitLabel = "Post";

export const postSubmittingLabel = "Posting…";

export const postOptionsLabel = "Post options";

export const editPostLabel = "Edit";

export const deletePostLabel = "Delete";

export const deletePostConfirm = "Delete this post? This can't be undone.";

export const keepPostLabel = "Keep post";

export const saveEditLabel = "Save";

export const cancelEditLabel = "Cancel";

export const editPostTextLabel = "Post text";

export const postNotFoundHeading = "Post not found";

export const postNotFoundBody =
  "This post does not exist, or you can't see it.";

export const addPhotosLabel = "Add photos";

export const postPhotoHint = "Up to 10 photos. JPEG, PNG, or WebP, up to 10 MB each.";

export const postPhotoLimit = "A post can have at most 10 photos.";

export const photoUploadingLabel = "Uploading…";

export const photoFailedLabel = "Failed";

export const retryPhotoLabel = "Retry";

export const photosPendingHint =
  "Wait for photos to finish uploading, or remove the ones that failed.";

export function removePhotoLabel(n: number): string {
  return `Remove photo ${n}`;
}

export function retryPhotoAriaLabel(n: number): string {
  return `Retry photo ${n}`;
}

export function draftPhotoAlt(n: number): string {
  return `Selected photo ${n}`;
}

export function photoFailedMessage(n: number, message: string): string {
  return `Photo ${n}: ${message}`;
}

export function photoByAlt(displayName: string): string {
  return `Photo by ${displayName}`;
}

export function openPhotoLabel(n: number, total: number): string {
  return `Open photo ${n} of ${total}`;
}

export function photoViewerLabel(n: number, total: number): string {
  return `Photo ${n} of ${total}`;
}

export function morePhotosLabel(count: number): string {
  return `+${count}`;
}

export const closePhotoLabel = "Close";

export const previousPhotoLabel = "Previous photo";

export const nextPhotoLabel = "Next photo";

export const postRateLimitedHeading = "Too many posts opened";

export const postRateLimitedBody =
  "You have opened a lot of posts. Try again in a few minutes.";

export const pageNotFoundHeading = "Page not found";

export const pageNotFoundBody = "This page could not be found.";

export const profileNotFoundHeading = "Profile not found";

export const profileNotFoundBody =
  "This username is not on Friendfold.";

export const profileRateLimitedHeading = "Too many profile views";

export const profileRateLimitedBody =
  "You have opened a lot of profiles. Try again in a few minutes.";

export const profileHandlePrefix = "@";

export const settingsNavLabel = "Settings";

export const onboardingUsernameHeading = "Choose a username";

export const onboardingUsernameBody =
  "This is how friends find you. You can change it later, at most once every 14 days.";

export const onboardingUsernameSubmit = "Continue";

export const usernameLabel = "Username";

export const settingsProfileHeading = "Edit profile";

export const settingsProfileSubmit = "Save profile";

export const settingsProfileSaved = "Profile saved.";

export const bioLabel = "Bio";

export const usernameCooldownMessage =
  "You can change your username again after the 14-day cooldown.";

export const usernameHint = "3–20 characters: lowercase letters, numbers, and underscores.";

export const avatarLabel = "Profile photo";

export const coverLabel = "Cover photo";

export const chooseAvatarLabel = "Choose profile photo";

export const chooseCoverLabel = "Choose cover photo";

export const removeAvatarLabel = "Remove photo";

export const removeCoverLabel = "Remove cover";

export const photoTypeHint = "JPEG, PNG, or WebP. Avatars up to 5 MB, covers up to 10 MB.";

export const photoTypeRejected = "Use a JPEG, PNG, or WebP image.";

export const photoTooLarge = "That file is too large.";

export const addFriendLabel = "Add friend";

export const requestedLabel = "Requested";

export const cancelRequestLabel = "Cancel request";

export const acceptFriendLabel = "Accept";

export const declineFriendLabel = "Decline";

export const friendsStatusLabel = "Friends";

export const unfriendLabel = "Unfriend";

export const unfriendConfirm = "Remove this friend?";

export const unfriendKeepLabel = "Keep friend";

export const friendSignInPrompt = "Sign in to add friends.";

export const friendsNavLabel = "Friends";

export const friendsHeading = "Friends";

export const friendsTabLabel = "Friends";

export const incomingTabLabel = "Incoming";

export const outgoingTabLabel = "Outgoing";

export const friendsEmpty = "No friends yet.";

export const incomingEmpty = "No incoming requests.";

export const outgoingEmpty = "No outgoing requests.";

export const loadMoreLabel = "Load more";

export const profileFriendsSignIn = "Sign in to see this person's friends.";

export const profileFriendsEmpty = "No friends to show.";

export function profileFriendsHeading(count: number): string {
  return count === 1 ? "1 friend" : `${count} friends`;
}

export const blockLabel = "Block";

export const blockConfirm =
  "Block this person? You will no longer see each other's profiles.";

export const blockKeepLabel = "Don't block";

export const unblockLabel = "Unblock";

export const appearanceHeading = "Appearance";

export const themeHeading = "Theme";

export const themeHint = "Your choice is saved on this device only.";

export const themeDeviceLabel = "Use device setting";

export const themeDeviceHint = "Matches your phone or computer.";

export const themeLightLabel = "Light";

export const themeDarkLabel = "Dark";

export const blocksHeading = "Blocked people";

export const blocksEmpty = "You have not blocked anyone.";

export const likeLabel = "Like";

export const signInToLikeLabel = "Sign in to like";

export const likeError = "We could not save that. Try again.";

export function likesCount(count: number): string {
  return count === 1 ? "1 like" : `${count} likes`;
}

/** The like button's name for screen readers. */
export function likeButtonName(count: number): string {
  return `${likeLabel}, ${likesCount(count)}`;
}

export const commentsHeading = "Comments";

export const commentsEmpty = "No comments yet.";

export const commentsLoadError = "Could not load comments.";

export const commentsMoreError = "Could not load more comments.";

export const commentLabel = "Write a comment";

export const commentPlaceholder = "Write a comment…";

export const commentSubmitLabel = "Comment";

export const commentAddedStatus = "Comment added";

export const commentDeletedLabel = "Comment deleted";

export const commentGoneError = "This is no longer available.";

export const signInToCommentLabel = "Sign in to comment";

export const editCommentLabel = "Comment text";

export const savingLabel = "Saving…";

export const deleteCommentConfirm = "Delete this comment? This can't be undone.";

export const keepCommentLabel = "Keep comment";

export const repliesLabel = "Replies";

export const replyLabel = "Reply";

export const replyPlaceholder = "Write a reply…";

export const replyAddedStatus = "Reply added";

export const viewMoreRepliesLabel = "View more replies";

export const repliesMoreError = "Could not load more replies.";

export function replyToLabel(displayName: string): string {
  return `Reply to ${displayName}`;
}

export function commentOptionsLabel(displayName: string): string {
  return `Options for ${displayName}'s comment`;
}

export function commentLengthLabel(length: number, max: number): string {
  return `${length} of ${max} characters`;
}

/** The comment link's name for screen readers. */
export function commentLinkName(count: number): string {
  return `${commentSubmitLabel}, ${count === 1 ? "1 comment" : `${count} comments`}`;
}

export const notificationsHeading = "Notifications";

export const markAllReadLabel = "Mark all as read";

export const notificationsEmpty = "No notifications yet.";

export const notificationsLoadError = "Could not load notifications.";

export const notificationsMoreError = "Could not load more notifications.";

export const seeAllNotificationsLabel = "See all notifications";

export const notificationsRateLimited =
  "You have checked your notifications a lot. Try again in a few minutes.";

export const notificationsSaveError = "We could not save that. Try again.";

/** Said before an unread notification, for screen readers. */
export const unreadPrefix = "Unread.";

/** The API stops counting at 100, so 100 means "100 or more". */
export function unreadBadge(count: number): string {
  return count > 99 ? "99+" : String(count);
}

/** The bell's name for screen readers. */
export function bellName(count: number): string {
  return count === 0
    ? notificationsHeading
    : `${notificationsHeading}, ${unreadBadge(count)} unread`;
}

/** Announced to screen readers when the count changes. */
export function unreadStatus(count: number): string {
  if (count === 0) {
    return "No unread notifications";
  }
  return count === 1 ? "1 unread notification" : `${unreadBadge(count)} unread notifications`;
}

export const friendRequestAction = "sent you a friend request";

export const friendAcceptAction = "accepted your friend request";

export const postCommentAction = "commented on your post";

export const commentReplyAction = "replied to your comment";

export const postLikeAction = "liked your post";

/** After the name of one person who liked a post, when `others` more did too. */
export function postLikeWithOthersAction(others: number): string {
  return `and ${others === 1 ? "1 other" : `${others} others`} ${postLikeAction}`;
}

/** Who liked a post, when none of them can be named. */
export function unnamedPeople(count: number): string {
  return count === 1 ? "Someone" : `${count} people`;
}
