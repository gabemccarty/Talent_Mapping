# Put this on GitHub Pages (3 steps)

1. **Turn on Pages**  
   On GitHub: your repo → **Settings** → **Pages**.  
   Under **Build and deployment**, set **Source** to **GitHub Actions**.

2. **Push to main**  
   Commit and push. The workflow will run and deploy the `static/` folder.

3. **Open your site**  
   After the workflow finishes (green check):  
   **https://\<your-username\>.github.io/\<repo-name\>/**  
   (Replace with your GitHub username and repo name.)

That’s it. To redeploy, push to `main` again.
