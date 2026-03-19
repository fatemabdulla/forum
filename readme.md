1. Completed Tasks (Done):
- html + css Done. All templates are functional and styled with a consistent ✅
- fix os.Remove (":memory:") (it doesnt do anything): Status: Done. Switched to a persistent file-based database (forum.db). Cleanup is now managed by manually deleting the .db file when a full reset is needed.✅
- fix liked-posts filter sql query. Status: Done. Corrected the logic in GetPosts to accurately reflect liked/disliked posts without affecting the global count.✅
- invalidate existing session on new login. Status: Done. Added DeleteUserSessions logic before creating a new session to ensure one active session per user.✅
- add server-side input length validation Status: Done. Constraints added for usernames, passwords, posts, and comments to prevent DB bloat and invalid entries.✅
- return proper status codes. Status: Done. All handlers now return correct HTTP codes (400, 401, 404, 500) with custom error pages.✅

2. New & Ongoing Tasks
Server Side Validation Enhancements:

Status: In Progress. Currently checking for input length (usernames, posts, etc.).

Goal: Increase Password Requirements. Update the validation logic to require a mix of uppercase letters, lowercase letters, numbers, and special characters (Regex implementation).

Debugging & UI Polish:

Status: Ongoing. Final testing to prevent database deadlocks during high-concurrency interactions (like simultaneous commenting and liking) and fixing any minor CSS alignment issues.

Deployment (Docker):

Status: To-Do. Create a multi stage Dockerfile to containerize the Go application and its SQLite environment for seamless deployment on any machine.