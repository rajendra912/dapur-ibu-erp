const AUTH_TOKEN_KEY = "dapur_ibu_token";
const AUTH_USER_KEY = "dapur_ibu_user";

const SIDEBAR_MENUS = [
  {
    href: "index.html",
    label: "Dashboard",
    icon: "bi-speedometer2",
    roles: ["OWNER", "ADMIN", "KITCHEN", "WAREHOUSE"]
  },
  {
    href: "orders.html",
    label: "Pesanan & Cutoff",
    icon: "bi-calendar-check",
    roles: ["ADMIN", "OWNER"]
  },
  {
    href: "recipes.html",
    label: "Resep & HPP",
    icon: "bi-journal-text",
    roles: ["OWNER", "KITCHEN", "ADMIN"]
  },
  {
    href: "mrp.html",
    label: "MRP & Pembelian",
    icon: "bi-cart-check",
    roles: ["OWNER", "WAREHOUSE", "KITCHEN"]
  },
  {
    href: "inventory.html",
    label: "Gudang & Master Bahan",
    icon: "bi-box-seam",
    roles: ["OWNER", "WAREHOUSE"]
  },
  {
    href: "users.html",
    label: "Manajemen User",
    icon: "bi-people",
    roles: ["OWNER", "ADMIN"]
  }
];

function getToken() {
  return localStorage.getItem(AUTH_TOKEN_KEY) || "";
}

function getCurrentUser() {
  try {
    const raw = localStorage.getItem(AUTH_USER_KEY);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

function setAuthSession(token, user) {
  localStorage.setItem(AUTH_TOKEN_KEY, token || "");
  localStorage.setItem(AUTH_USER_KEY, JSON.stringify(user || null));
}

function clearAuthSession() {
  localStorage.removeItem(AUTH_TOKEN_KEY);
  localStorage.removeItem(AUTH_USER_KEY);
}

function logout() {
  clearAuthSession();
  window.location.href = "/login.html";
}

function escapeHtml(value) {
  return String(value ?? "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function formatRupiah(value) {
  const num = Number(value) || 0;
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    minimumFractionDigits: 0,
    maximumFractionDigits: 2
  }).format(num);
}

function formatNumber(value, decimals = 2) {
  const num = Number(value) || 0;
  return new Intl.NumberFormat("id-ID", {
    maximumFractionDigits: decimals
  }).format(num);
}

function roleBadgeClass(role) {
  switch ((role || "").toUpperCase()) {
    case "OWNER":
      return "bg-dark text-white";
    case "ADMIN":
      return "bg-primary";
    case "KITCHEN":
      return "bg-warning text-dark";
    case "WAREHOUSE":
      return "bg-success";
    default:
      return "bg-secondary";
  }
}

function showAlert(containerId, message, type = "danger") {
  const el = document.getElementById(containerId);
  if (!el) return;
  if (!message) {
    el.innerHTML = "";
    return;
  }
  el.innerHTML = `
    <div class="alert alert-${escapeHtml(type)} alert-dismissible fade show" role="alert">
      ${escapeHtml(message)}
      <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>
    </div>
  `;
}

async function apiFetch(endpoint, options = {}) {
  const {
    skipAuth = false,
    skipAuthRedirect = false,
    headers: customHeaders = {},
    body,
    ...rest
  } = options;

  const headers = {
    Accept: "application/json",
    ...customHeaders
  };

  if (!skipAuth) {
    const token = getToken();
    if (token) {
      headers["Authorization"] = `Bearer ${token}`;
    }
  }

  let finalBody = body;
  if (body !== undefined && body !== null && !(body instanceof FormData)) {
    if (!headers["Content-Type"]) {
      headers["Content-Type"] = "application/json";
    }
    if (typeof body !== "string") {
      finalBody = JSON.stringify(body);
    }
  }

  const response = await fetch(endpoint, {
    ...rest,
    headers,
    body: finalBody
  });

  const text = await response.text();
  let data = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = { raw: text };
    }
  }

  if (response.status === 401) {
    if (!skipAuthRedirect && !window.location.pathname.endsWith("/login.html")) {
      clearAuthSession();
      window.location.href = "/login.html";
    }
    const err = new Error(data?.error || "Unauthorized: silakan login kembali.");
    err.status = 401;
    err.data = data;
    throw err;
  }

  if (!response.ok) {
    const message =
      data?.error ||
      data?.message ||
      (typeof text === "string" && text.trim()) ||
      `Request gagal (HTTP ${response.status})`;
    const err = new Error(message);
    err.status = response.status;
    err.data = data;
    throw err;
  }

  return data;
}

function requireAuth(allowedRoles = []) {
  const token = getToken();
  const user = getCurrentUser();
  if (!token || !user || !user.role) {
    clearAuthSession();
    window.location.href = "/login.html";
    return null;
  }

  if (Array.isArray(allowedRoles) && allowedRoles.length > 0) {
    const normalized = allowedRoles.map((r) => String(r).toUpperCase());
    if (!normalized.includes(String(user.role).toUpperCase())) {
      user._forbidden = true;
    }
  }
  return user;
}

function buildNavMarkup(activePage, userRole) {
  const role = String(userRole || "").toUpperCase();
  return SIDEBAR_MENUS.filter((item) => item.roles.includes(role))
    .map((item) => {
      const isActive = activePage === item.href ? "active" : "";
      return `
        <a class="nav-link ${isActive}" href="/${item.href}">
          <i class="bi ${item.icon}"></i>
          <span>${escapeHtml(item.label)}</span>
        </a>
      `;
    })
    .join("");
}

function renderLayout(activePage, pageTitle) {
  const user = getCurrentUser() || { username: "Guest", role: "-" };
  const role = String(user.role || "").toUpperCase();
  const navHtml = buildNavMarkup(activePage, role);

  let appContent = document.getElementById("app-content");
  if (!appContent) {
    appContent = document.createElement("div");
    appContent.id = "app-content";
    while (document.body.firstChild) {
      appContent.appendChild(document.body.firstChild);
    }
  }

  const shell = document.createElement("div");
  shell.className = "erp-wrapper";
  shell.innerHTML = `
    <aside class="erp-sidebar d-none d-lg-flex">
      <div class="sidebar-brand">
        <div class="d-flex align-items-center gap-2">
          <span class="fs-4">🍲</span>
          <div>
            <div class="fw-bold lh-sm">Dapur Ibu ERP</div>
            <small class="text-secondary">Sistem Produksi Katering</small>
          </div>
        </div>
      </div>
      <nav class="nav flex-column p-3 flex-grow-1">
        ${navHtml}
      </nav>
      <div class="p-3 border-top border-secondary border-opacity-25 small text-secondary">
        Login sebagai <strong class="text-white">${escapeHtml(user.username)}</strong>
      </div>
    </aside>

    <div class="offcanvas offcanvas-start offcanvas-erp d-lg-none" tabindex="-1" id="mobileSidebar">
      <div class="offcanvas-header border-bottom border-secondary border-opacity-25">
        <h5 class="offcanvas-title fw-bold">🍲 Dapur Ibu ERP</h5>
        <button type="button" class="btn-close btn-close-white" data-bs-dismiss="offcanvas" aria-label="Close"></button>
      </div>
      <div class="offcanvas-body">
        <nav class="nav flex-column">
          ${navHtml}
        </nav>
      </div>
    </div>

    <div class="erp-main">
      <header class="erp-topbar">
        <div class="d-flex align-items-center gap-2">
          <button class="btn btn-outline-secondary btn-sm d-lg-none" type="button" data-bs-toggle="offcanvas" data-bs-target="#mobileSidebar" aria-label="Menu">
            <i class="bi bi-list fs-5"></i>
          </button>
          <h1 class="h5 mb-0 fw-semibold">${escapeHtml(pageTitle || "Dapur Ibu ERP")}</h1>
        </div>
        <div class="d-flex align-items-center gap-2">
          <span class="d-none d-sm-inline text-muted small">
            <i class="bi bi-person-circle me-1"></i>${escapeHtml(user.username)}
          </span>
          <span class="badge ${roleBadgeClass(role)}">${escapeHtml(role)}</span>
          <button id="btn-logout" class="btn btn-outline-danger btn-sm" type="button">
            <i class="bi bi-box-arrow-right me-1"></i>Logout
          </button>
        </div>
      </header>
      <main id="erp-main-slot" class="erp-content"></main>
    </div>
  `;

  document.body.innerHTML = "";
  document.body.appendChild(shell);

  const mainSlot = document.getElementById("erp-main-slot");
  if (user._forbidden) {
    mainSlot.innerHTML = `
      <div class="alert alert-danger">
        <i class="bi bi-shield-lock me-2"></i>
        <strong>Akses Ditolak (403):</strong> Role <code>${escapeHtml(role)}</code> tidak diizinkan mengakses halaman ini.
      </div>
    `;
  } else {
    mainSlot.appendChild(appContent);
  }

  const logoutBtn = document.getElementById("btn-logout");
  if (logoutBtn) {
    logoutBtn.addEventListener("click", logout);
  }
}
