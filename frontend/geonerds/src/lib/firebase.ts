import { initializeApp, getApps } from "firebase/app";
import { getAuth, GoogleAuthProvider } from "firebase/auth";

const firebaseConfig = {
  apiKey: "AIzaSyDg7S2Dzo4cpfspbc5QMPhsTU6337ezWLY",
  authDomain: "geonerds-bluelayslover.firebaseapp.com",
  projectId: "geonerds-bluelayslover",
  storageBucket: "geonerds-bluelayslover.firebasestorage.app",
  messagingSenderId: "693565725507",
  appId: "1:693565725507:web:9f94aff611bcf3d3f1edf6",
  measurementId: "G-N9XW4Q4J4G",
};

// Prevent re-initialization in Next.js hot reload
const app = getApps().length === 0 ? initializeApp(firebaseConfig) : getApps()[0];
const auth = getAuth(app);
const googleProvider = new GoogleAuthProvider();

export { app, auth, googleProvider };
