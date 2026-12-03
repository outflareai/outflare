---
kind: improvement
area: connectors
---
A connection whose provider keeps refusing its sign-in or key now sends the new Connection failing alert, once each time it starts failing. Outflare also checks a failing connection again every six hours and marks it connected as soon as it works.
