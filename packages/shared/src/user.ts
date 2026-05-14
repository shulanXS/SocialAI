// ========== User Types ==========

export interface UserInfo {
  id: string;
  username: string;
  email: string;
  created_at: string;
}

// Token response from login/register/refresh
export interface TokenResponse {
  access_token: string;
  refresh_token: string;
  expires_in: number;
  user: UserInfo;
}
