import { initializeApp } from "https://www.gstatic.com/firebasejs/9.22.2/firebase-app.js";
import {
  getAuth,
  signOut,
  onAuthStateChanged,
  GoogleAuthProvider,
  TwitterAuthProvider, // Added TwitterAuthProvider
  signInWithPopup,
} from "https://www.gstatic.com/firebasejs/9.22.2/firebase-auth.js";

// web app  Firebase configuration , is this supposed to be public i am not sure
const firebaseConfig = {
  apiKey: "AIzaSyDg7S2Dzo4cpfspbc5QMPhsTU6337ezWLY",

  authDomain: "geonerds-bluelayslover.firebaseapp.com",

  projectId: "geonerds-bluelayslover",

  storageBucket: "geonerds-bluelayslover.firebasestorage.app",

  messagingSenderId: "693565725507",

  appId: "1:693565725507:web:9f94aff611bcf3d3f1edf6",

  measurementId: "G-N9XW4Q4J4G",
};

const app = initializeApp(firebaseConfig);

const auth = getAuth(app);

function showError(msg) {
  document.getElementById("error-message").innerText = msg;
}

async function twitterLogin() {
  const provider = new TwitterAuthProvider();
  await signInWithPopup(auth, provider);
}

async function googleLogin() {
  const provider = new GoogleAuthProvider();
  await signInWithPopup(auth, provider);
}

async function logout() {
  await signOut(auth);
}

window.googleLogin = googleLogin;
window.twitterLogin = twitterLogin;
window.logout = logout;

onAuthStateChanged(auth, (user) => {
  if (user) {
    console.log("user logged in ", user.email);

    user.getIdToken().then((token) => {
      console.log("firebase token generated", token);

      window.location.href = "/home/";
    });
    localStorage.setItem("token", token);

    console.log("YAHAN TAK CODE NHI AA RHA NAA A???????");
    // this token , send it to backend mainly go to verify
    // some things and then this will touch the db
  } else {
    console.log("Logged out ");
  }
});
