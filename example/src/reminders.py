"""Reminders: a local notification at each habit's usual time."""

from datetime import date, datetime

from store import Habit, Store


def notify(title: str, body: str) -> None:
    """Hand a notification to the operating system."""
    print(f"[notification] {title}: {body}")


# bondstone: REQ-REM-001
def send_due_reminders(store: Store, now: datetime) -> list[str]:
    """Remind of every habit whose usual time is now, and return their names."""
    sent = []
    for habit in store.habits_at(now.strftime("%H:%M")):
        if skip_reminder(store, habit, now.date()):
            continue
        notify("Time to " + habit.name, "Log it once you are done.")
        sent.append(habit.name)
    return sent


# bondstone: REQ-REM-002
def skip_reminder(store: Store, habit: Habit, day: date) -> bool:
    """A habit that is already done that day gets no reminder."""
    return store.is_done(habit, day)
