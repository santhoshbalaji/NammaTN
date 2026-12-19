export type FeedbackCategory =
  | 'bug'
  | 'suggestion'
  | 'content_correction'
  | 'accessibility'
  | 'other';

export type FeedbackStatus = 'new' | 'reviewing' | 'planned' | 'resolved' | 'closed';
export type FeedbackPriority = 'low' | 'normal' | 'high';
export type FeedbackIdentity = '' | 'signed_in' | 'anonymous';

export interface FeedbackAdminFilters {
  status?: FeedbackStatus | '';
  category?: FeedbackCategory | '';
  rating?: number | null;
  identity?: FeedbackIdentity;
  q?: string;
  limit?: number;
  offset?: number;
}
