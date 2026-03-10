# How to move the Recruiter Export extension to another computer

---

## Part 1: On this computer (where the extension code lives)

### Step 1: Find the zip file

- The file is named **`recruiter-export-extension.zip`**.
- It’s in your project folder: **`talent-mapping-product`** (same folder that has `static`, `internal`, `main.go`, etc.).
- If you don’t see it, run the zip command again or create the zip from the `chrome_extension` folder (see “Option B” below).

### Step 2: Copy the zip to the other computer

Use any method you like:

- **USB drive:** Copy `recruiter-export-extension.zip` onto the drive, plug it into the other computer, and copy the file from the drive to that computer (e.g. to the Desktop or Downloads folder).
- **Email:** Attach `recruiter-export-extension.zip` and send it to yourself. Open the email on the other computer and download the attachment.
- **Cloud (Google Drive, Dropbox, etc.):** Upload the zip file, then on the other computer open the same cloud folder and download the file.

---

## Part 2: On the other computer

### Step 3: Unzip the file

- **Mac:** Double‑click **`recruiter-export-extension.zip`**. A new folder with the same name (but no `.zip`) will appear next to it. That folder is your “extension folder.”
- **Windows:** Right‑click **`recruiter-export-extension.zip`** → **Extract All…** → choose a location → **Extract**. The new folder that appears is your “extension folder.”
- Remember where that folder is (e.g. Desktop or Downloads). You’ll need to point Chrome at it in the next step.

### Step 4: Turn on Developer mode in Chrome

1. Open **Google Chrome** on the other computer.
2. In the address bar, type: **`chrome://extensions`** and press Enter.
3. At the top right, find the switch that says **“Developer mode”** and turn it **ON**.

### Step 5: Load the extension

1. On the same page (`chrome://extensions`), click the button **“Load unpacked”** (top left).
2. A window will open asking you to pick a folder.
3. Choose the **folder you got from unzipping** (the one that contains `manifest.json`, `background.js`, `popup.html`, etc.). Do **not** select the .zip file—select the **unzipped folder**.
4. Click **Select** (or **Open** / **Choose folder**, depending on your OS).

The **Recruiter Export** extension should appear in the list. You can pin it from the puzzle icon in the Chrome toolbar if you want.

---

## If you don’t have the zip file (Option B)

On **this** computer:

1. Find the folder that has the extension code (the one with `manifest.json`, `background.js`, `popup.html`, etc.). It’s often named something like **`chrome_extension`** and might be next to your `talent-mapping-product` folder.
2. Copy that **entire folder** (e.g. onto a USB drive or into a cloud folder).
3. On the **other** computer, copy that folder onto the Desktop or somewhere easy to find.
4. In Chrome on the other computer, go to **`chrome://extensions`** → turn on **Developer mode** → **Load unpacked** → select that **folder** (not a zip, the actual folder with the files inside).

---

## Quick checklist

- [ ] Zip (or extension folder) copied to the other computer  
- [ ] Zip unzipped so you have a folder with `manifest.json` and the rest of the files  
- [ ] Chrome open, `chrome://extensions` in the address bar  
- [ ] Developer mode ON  
- [ ] “Load unpacked” clicked, then the **unzipped folder** selected  

After that, the extension is installed on the other machine.
