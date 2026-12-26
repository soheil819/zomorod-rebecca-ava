import type { UserInfo, AppClient } from "./user";

export interface InitialData {
  user?: UserInfo; // User data as structured object from template
  links?: string[];
  apps?: AppClient[];
}

declare global {
  interface Window {
    __INITIAL_DATA__?: InitialData;
    __REBECCA_THEME_CONFIG__?: {headers:Record<string,string>; apps?:AppClient[]};
  }
}

export {};
