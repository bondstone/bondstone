"""Habits: create them, log when they are done, archive them."""

from datetime import date


# bondstone: REQ-HAB-001
def create_habit(store, name, usual_time):
    habit = {"name": name, "usual_time": usual_time, "done": set(), "archived": False}
    store.append(habit)
    return habit


# bondstone: REQ-HAB-002
def log_completion(habit, day=None):
    habit["done"].add(day or date.today())


# bondstone: REQ-HAB-003
def archive_habit(habit):
    habit["archived"] = True
