import { NotificationBell } from "@/features/notification";
import { UserBadge } from "@/entities/user";

import { headerText } from "../constants/header-text";

type UserPanelProps = {
  role?: string | null;
};

export const UserPanel = ({ role }: UserPanelProps) => {
  const user =
    role === "Instructor"
      ? headerText.instructor
      : role === "Teacher"
        ? headerText.teacher
        : headerText.user;

  return (
    <div className="flex gap-6">
      <NotificationBell />
      <UserBadge
        name={user.name}
        role={user.role}
        avatarUrl={user.avatarUrl || undefined}
        profileHref={user.profileHref}
      />
    </div>
  );
};
