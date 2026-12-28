import { StrictMode, useEffect } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter, Link, Route, Routes, useLocation } from "react-router-dom";
import "@fontsource/metropolis/400.css";
import "@fontsource/metropolis/600.css";
import "@fontsource/metropolis/700.css";
import "./styles.css";
import { Header } from "./components";
import Auth from "./pages/Auth";
import Cart from "./pages/Cart";
import Home from "./pages/Home";
import { OrderPage, Orders } from "./pages/Orders";
import Product from "./pages/Product";
import Store from "./pages/Store";
import { ShopProvider } from "./state";

function ScrollToTop() {
  const { pathname } = useLocation();
  useEffect(() => { window.scrollTo(0, 0); }, [pathname]);
  return null;
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <BrowserRouter>
      <ShopProvider>
        <ScrollToTop />
        <Header />
        <Routes>
          <Route path="/" element={<Home />} />
          <Route path="/store" element={<Store />} />
          <Route path="/product/:slug" element={<Product />} />
          <Route path="/cart" element={<Cart />} />
          <Route path="/login" element={<Auth />} />
          <Route path="/register" element={<Auth key="register" register />} />
          <Route path="/orders" element={<Orders />} />
          <Route path="/orders/:id" element={<OrderPage />} />
          <Route path="*" element={<main className="wrap"><h1>Page not found</h1><Link className="button" to="/">Go to the homepage</Link></main>} />
        </Routes>
        <footer><div className="wrap"><b>KeyNook</b><p>A demo project. Product names belong to their owners. Sellers, prices and keys are invented.</p></div></footer>
      </ShopProvider>
    </BrowserRouter>
  </StrictMode>,
);
