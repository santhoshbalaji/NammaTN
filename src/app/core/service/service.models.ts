// Government-side "Right to Service" status of a grievance — mirrors
// backend/internal/store/service.go ServiceState.

export type ServiceStatus = 'received' | 'acknowledged' | 'in_progress' | 'action_taken' | 'resolved' | 'rejected';
export type SLAState = 'open' | 'on_time' | 'due_soon' | 'breached' | 'resolved' | 'rejected';

export interface ServiceState {
  issueId: number;
  serviceStatus: ServiceStatus;
  serviceNote?: string;
  acknowledgedAt?: string | null;
  slaDays?: number | null;
  slaDueAt?: string | null;
  resolvedAt?: string | null;
  escalatedAt?: string | null;
  serviceUpdatedBy?: string;
  citizenRating?: number | null;
  slaState: SLAState;
  daysLeft?: number | null;
}
