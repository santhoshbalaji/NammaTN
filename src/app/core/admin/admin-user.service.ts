import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { User } from '../auth/auth.models';

/**
 * Admin-only user provisioning: create an account with an admin-supplied
 * password, rename a user, or set a new password. Specialised roles and their
 * scoped assignments (official/representative/admin) are layered on afterwards
 * through OfficialService.promote / RepresentativeService.assign / the users
 * admin-role endpoint — this service only handles the base account.
 */
@Injectable({ providedIn: 'root' })
export class AdminUserService {
  private readonly http = inject(HttpClient);
  private readonly api = environment.apiUrl;

  /** Create a user with an admin-supplied password (base 'user' role only). */
  create(email: string, displayName: string, password: string): Observable<User> {
    return this.http.post<User>(`${this.api}/admin/users`, { email, displayName, password });
  }

  /** Edit an existing user's display name. */
  updateName(userId: string, displayName: string): Observable<User> {
    return this.http.patch<User>(`${this.api}/users/${userId}`, { displayName });
  }

  /** Set a new password for a user. */
  resetPassword(userId: string, password: string): Observable<User> {
    return this.http.post<User>(`${this.api}/users/${userId}/reset-password`, { password });
  }

  /** Grant the 'admin' role to a user (used when provisioning an admin account). */
  grantAdmin(userId: string): Observable<User> {
    return this.http.post<User>(`${this.api}/users/${userId}/admin-role`, {});
  }
}
