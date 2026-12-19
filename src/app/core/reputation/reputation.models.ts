export interface BadgeMeta {
  slug: string;
  label: string;
  awardedAt?: string;
}

/** One badge in the full catalog, marked earned or locked (for progress UI). */
export interface BadgeStatus {
  slug: string;
  label: string;
  criteria: string;
  earned: boolean;
  awardedAt?: string;
}

export interface ReputationStats {
  reportsFiled: number;
  reportsVerified: number;
  reportsResolved: number;
  votesCast: number;
  updatesPosted: number;
  currentStreak: number;
  longestStreak: number;
}

export interface Reputation {
  points: number;
  level: string;
  nextLevel?: string;
  nextLevelPoints?: number;
  stats?: ReputationStats;
  badges: BadgeMeta[];
  allBadges?: BadgeStatus[];
  /** Only present on the owner's own reputation. */
  leaderboardOptIn?: boolean;
}

/** One ranked citizen on the public Top Contributors board. */
export interface ContributorRow {
  rank: number;
  displayName: string;
  points: number;
  level: string;
  reportsFiled: number;
  reportsResolved: number;
}
