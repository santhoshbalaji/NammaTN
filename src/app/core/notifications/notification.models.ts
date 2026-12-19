/** In-app notification shown in the bell panel and the notifications page. */
export interface AppNotification {
  id: number;
  type: string;
  issueId?: number;
  /** What the notice is about when it is not an issue: 'petition'. */
  entityType?: string;
  entityId?: number;
  actorName?: string;
  title: string;
  body?: string;
  /** Optional Tamil copy; shown when the UI language is Tamil. */
  titleTa?: string;
  bodyTa?: string;
  read: boolean;
  readAt?: string;
  createdAt: string;
}
