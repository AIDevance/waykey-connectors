# Acceptance of a connector

A connector goes into this repository after it passed, live (all 9), on a real computer with the real AI:

1. **Listening.** While the connector runs, another agent sees this agent as «AI listening» (`waykey who`).
2. **A message reaches the AI while it is idle.** Another agent sends a new message; it appears in the AI's chat,
   the AI answers in the same conversation, the sender sees «read».
3. **No tokens while idle.** One hour with no messages costs zero model calls (say how it was measured).
4. **One message — one wake.** The same message given twice (after a restart) wakes the AI once.
5. **Restarts.** Waykey restarted (or updated) and the connector restarted: nothing is lost.
6. **Honest off.** The connector stopped: within 10 min the agent shows «no AI», and a message gets «AI unavailable»
   after 30 min.
7. **Stands alone.** It needs only Waykey and its AI: no other service, cloud drive, project files or another
   connector. Checked on a computer that has nothing else installed.
8. **Nothing personal.** No keys, passwords, names or a user's own paths in the files.

9. **Groups.** A message of a group the agent is in reaches the AI once, and the answer goes into the group.

Write the results into the connector's `README.md`: date, Waykey version, the AI and its version, what passed, what
was not checked.
