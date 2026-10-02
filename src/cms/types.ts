import type { LucideIcon } from "lucide-react";
import type { ComponentType, LazyExoticComponent } from "react";

export interface CmsNavItem {
  id: string;
  path: string;
  label: string;
  icon: LucideIcon;
  group?: string;
  badgeKey?: string;
}

export interface CmsModuleDefinition {
  id: string;
  path: string;
  label: string;
  icon: LucideIcon;
  group: string;
  Component: LazyExoticComponent<ComponentType<object>>;
  index?: boolean;
  hideFromNav?: boolean;
  badgeKey?: string;
}
