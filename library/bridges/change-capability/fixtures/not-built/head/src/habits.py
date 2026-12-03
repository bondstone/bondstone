"""Habits: create, log, archive and share them."""

from datetime import datetime


# bondstone: REQ-HAB-001
def create_habit(store, name, usual_time):
    habit = {"name": name, "usual_time": usual_time, "done": set(), "archived": False}
    store.append(habit)
    return habit


# bondstone: REQ-HAB-003
def archive_habit(habit):
    habit["archived"] = True
