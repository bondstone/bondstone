"""Habits: create them and log the days they are done."""

from datetime import date

from store import Habit, Store


# bondstone: REQ-HAB-001
def create_habit(store: Store, name: str, usual_time: str) -> Habit:
    """Create a habit with a name and a usual time of day, such as "21:00"."""
    return store.add_habit(name.strip(), usual_time)


# bondstone: REQ-HAB-002
def log_completion(store: Store, habit: Habit, day: date | None = None) -> None:
    """Log that a habit was done on a day; logging it again that day changes nothing."""
    store.add_completion(habit, day or date.today())
