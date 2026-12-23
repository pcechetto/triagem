# triagem

Adds "Collect evidence" to the menu of a pod, a Deployment or a node, and a page to each cluster where the name that came in the alert is pasted. It says what may be wrong, with the evidence, and downloads the package for the ticket.

- It runs in the browser, with the Rancher session of whoever clicks: each person reads only what they already can. Nothing is installed in the clusters.
- It only reads. It never reads Secrets or ConfigMaps, and values of environment variables are redacted.
- The package has parts of the logs of the application. Send it only to people who may see them.

Guide: https://github.com/pcechetto/triagem/blob/main/docs/rancher-extension.md
