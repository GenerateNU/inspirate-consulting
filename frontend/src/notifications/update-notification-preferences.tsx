import { useEffect, useState } from "react";
import {
  useGetNotificationPreferences,
  useUpdateNotificationPreferences,
} from "../api/endpoints";
import { ErrorMessage } from "@/components/ui/error-message";
import { Button } from "@/components/ui/button";
import { FormSkeleton } from "@/components/loading-skeletons";

export default function UpdateNotificationPreferences() {
  const {
    data: prefs,
    error,
    isLoading,
    refetch,
  } = useGetNotificationPreferences();
  const update = useUpdateNotificationPreferences();

  const [emailEnabled, setEmailEnabled] = useState(true);
  const [weeklySummaryEnabled, setWeeklySummaryEnabled] = useState(true);
  const [dueDateNotificationsEnabled, setDueDateNotificationsEnabled] =
    useState(true);
  const [daysBeforeDue, setDaysBeforeDue] = useState(1);
  const [notifyPastDue, setNotifyPastDue] = useState(true);
  const [status, setStatus] = useState("");

  // Pre-fill the form with GET request (current preferences).
  useEffect(() => {
    if (prefs) {
      setEmailEnabled(prefs.email_enabled);
      setWeeklySummaryEnabled(prefs.weekly_summary_enabled);
      setDueDateNotificationsEnabled(prefs.due_date_notifications_enabled);
      setDaysBeforeDue(prefs.days_before_due);
      setNotifyPastDue(prefs.notify_past_due);
    }
  }, [prefs]);

  const handleSubmit = (event: React.SubmitEvent<HTMLFormElement>) => {
    event.preventDefault();
    setStatus("");
    update.mutate(
      {
        data: {
          email_enabled: emailEnabled,
          weekly_summary_enabled: weeklySummaryEnabled,
          due_date_notifications_enabled: dueDateNotificationsEnabled,
          days_before_due: daysBeforeDue,
          notify_past_due: notifyPastDue,
        },
      },
      { onSuccess: () => setStatus("Saved.") },
    );
  };

  if (isLoading) {
    return (
      <div className="form-container">
        <h2>Notification Preferences</h2>
        <FormSkeleton label="Loading notification preferences" />
      </div>
    );
  }

  if (error || !prefs) {
    return (
      <div className="form-container">
        <h2>Notification Preferences</h2>
        <ErrorMessage
          variant="banner"
          title="Couldn't load your preferences"
          error={error}
          message={error ? undefined : "No preferences found."}
          onRetry={refetch}
        />
      </div>
    );
  }

  return (
    <div className="form-container">
      <h2>Notification Preferences</h2>
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label>
            <input
              type="checkbox"
              checked={emailEnabled}
              onChange={(e) => setEmailEnabled(e.target.checked)}
            />
            Email notifications enabled
          </label>
        </div>

        <div className="form-group">
          <label>
            <input
              type="checkbox"
              checked={weeklySummaryEnabled}
              onChange={(e) => setWeeklySummaryEnabled(e.target.checked)}
            />
            Weekly summary of outstanding assignments
          </label>
        </div>

        <div className="form-group">
          <label>
            <input
              type="checkbox"
              checked={dueDateNotificationsEnabled}
              onChange={(e) => setDueDateNotificationsEnabled(e.target.checked)}
            />
            Reminder before an assignment is due
          </label>
        </div>

        <div className="form-group">
          <label>Days before due date to send the reminder:</label>
          <input
            type="number"
            min={0}
            value={daysBeforeDue}
            onChange={(e) => setDaysBeforeDue(Number(e.target.value))}
            disabled={!dueDateNotificationsEnabled}
          />
        </div>

        <div className="form-group">
          <label>
            <input
              type="checkbox"
              checked={notifyPastDue}
              onChange={(e) => setNotifyPastDue(e.target.checked)}
            />
            Notify when an assignment becomes past due
          </label>
        </div>

        <Button type="submit" loading={update.isPending}>
          Save Preferences
        </Button>
      </form>
      {status && <p>{status}</p>}
      <ErrorMessage error={update.error} prefix="Couldn't save preferences" />
    </div>
  );
}
