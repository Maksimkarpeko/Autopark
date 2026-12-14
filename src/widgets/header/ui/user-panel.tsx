import { NotificationBell } from "@/features/notification";
import { UserBadge } from "@/entities/user";

import { headerText } from "../constants/header-text";

type UserPanelProps = {
  role?: string | null;
};

const panelByRole: Record<string, (typeof headerText)[keyof typeof headerText]> = {
  Instructor: headerText.instructor,
  Teacher: headerText.teacher,
  Mechanic: headerText.mechanic,
  User: headerText.user,
};

export const UserPanel = ({ role }: UserPanelProps) => {
  const user = role ? (panelByRole[role] ?? headerText.user) : headerText.user;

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
