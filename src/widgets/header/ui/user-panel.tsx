import { NotificationBell } from "@/features/notification";
import { UserBadge } from "@/entities/user";

import { headerText } from "../constants/header-text";

export const UserPanel = () => {
  const { name, role, avatarUrl } = headerText.user;

  return (
    <div className="flex gap-6">
      <NotificationBell />
      <UserBadge name={name} role={role} avatarUrl={avatarUrl} />
    </div>
  );
};
