// ghl-nav.js renders the nav bar of the GHL simulator pages in place of the
// script tag that loads it: the agency menu with the root home and custom
// page, the locations menu with the home and custom page of each location of
// the signed in company, and the logout button when there is a signed in user.
// It needs the bootstrap css and js bundle in the page.
(function () {
    const AUTH_KEY = "ghl.auth"

    const style = document.createElement("style")
    style.textContent = `
        .sim-nav { background: #1f2328; }
        .sim-logo { background: #CC7722; color: #fff; font-weight: 700; font-size: .75rem; letter-spacing: .04em; padding: .2rem .45rem; border-radius: .35rem; }
        .sim-nav .nav-link { padding: .35rem .8rem; border-radius: .4rem; color: rgba(255, 255, 255, .7); }
        .sim-nav .nav-link:hover { color: #fff; background: rgba(255, 255, 255, .06); }
        .sim-nav .nav-link.active { color: #fff; background: rgba(255, 255, 255, .14); }
        .sim-locations { max-height: 70vh; overflow-y: auto; }
    `
    document.head.appendChild(style)

    function loadAuth() {
        try {
            return JSON.parse(localStorage.getItem(AUTH_KEY) || "null")
        } catch {
            return null
        }
    }

    // logout removes the saved authentication and goes back to sign in
    window.logout = function () {
        localStorage.removeItem(AUTH_KEY)
        window.location.replace("/auth")
    }

    const auth = loadAuth()
    const path = window.location.pathname
    // the location open in the page, only from a /location/:locationId path
    const locationMatch = path.match(/^\/location\/([^/]+)/)
    const locationId = locationMatch ? decodeURIComponent(locationMatch[1]) : null
    // the page open: home, custom or none of them (as the auth page)
    const page = /^(\/location\/[^/]+)?\/?$/.test(path) ? "home"
        : /^(\/location\/[^/]+)?\/custom\/?$/.test(path) ? "custom"
        : null
    const pages = [["home", "Home", ""], ["custom", "Custom page", "/custom"]]

    const nav = document.createElement("nav")
    nav.className = "navbar navbar-expand navbar-dark sim-nav px-3 py-2"
    nav.innerHTML = `
        <a class="navbar-brand d-flex align-items-center gap-2 me-4" href="/">
            <span class="sim-logo">GHL</span><span class="fw-semibold">Simulator</span>
        </a>
        <ul class="navbar-nav flex-row gap-1 me-auto">
            <li class="nav-item dropdown">
                <a id="menu-agency" class="nav-link dropdown-toggle" href="#" role="button" data-bs-toggle="dropdown" aria-expanded="false">Agency</a>
                <ul id="menu-agency-items" class="dropdown-menu dropdown-menu-dark"></ul>
            </li>
            <li class="nav-item dropdown">
                <a id="menu-locations" class="nav-link dropdown-toggle" href="#" role="button" data-bs-toggle="dropdown" aria-expanded="false">Locations</a>
                <ul id="menu-locations-items" class="dropdown-menu dropdown-menu-dark sim-locations"></ul>
            </li>
        </ul>
    `
    if (auth && auth.user) {
        const logoutBtn = document.createElement("button")
        logoutBtn.className = "btn btn-outline-light btn-sm px-3"
        logoutBtn.textContent = "Logout"
        logoutBtn.addEventListener("click", window.logout)
        nav.appendChild(logoutBtn)
    }
    document.currentScript.replaceWith(nav)

    const agencyMenu = nav.querySelector("#menu-agency")
    const agencyItems = nav.querySelector("#menu-agency-items")
    const locationsMenu = nav.querySelector("#menu-locations")
    const locationsItems = nav.querySelector("#menu-locations-items")

    function markActive(link, active) {
        if (!active) return
        link.classList.add("active")
        link.setAttribute("aria-current", "page")
    }

    // addPageLinks adds the home and custom page links under base to the menu
    function addPageLinks(menu, base, isOpen, className) {
        for (const [key, label, suffix] of pages) {
            const li = document.createElement("li")
            const a = document.createElement("a")
            a.className = className
            a.href = (base + suffix) || "/"
            a.textContent = label
            markActive(a, isOpen && key === page)
            li.appendChild(a)
            menu.appendChild(li)
        }
    }

    function showText(menu, text) {
        menu.innerHTML = ""
        const li = document.createElement("li")
        const span = document.createElement("span")
        span.className = "dropdown-item-text text-body-secondary"
        span.textContent = text
        li.appendChild(span)
        menu.appendChild(li)
    }

    const inAgency = !locationId && page !== null
    markActive(agencyMenu, inAgency)
    addPageLinks(agencyItems, "", inAgency, "dropdown-item")
    markActive(locationsMenu, !!locationId)

    async function loadLocations() {
        if (!auth || !auth.user) return showText(locationsItems, "Not signed in")
        showText(locationsItems, "Loading…")
        let companies
        try {
            const resp = await fetch("/sim/companies")
            if (!resp.ok) throw new Error(`status ${resp.status}`)
            companies = await resp.json()
        } catch (err) {
            return showText(locationsItems, `Failed to load the locations: ${err.message || err}`)
        }
        const company = companies.find(c => c.companyId === auth.user.companyId)
        const locations = company ? company.locations : []
        if (!locations.length) return showText(locationsItems, "No locations")
        locationsItems.innerHTML = ""
        locations.forEach((loc, i) => {
            if (i > 0) {
                const divider = document.createElement("li")
                divider.innerHTML = '<hr class="dropdown-divider">'
                locationsItems.appendChild(divider)
            }
            const header = document.createElement("li")
            const h = document.createElement("h6")
            h.className = "dropdown-header"
            h.textContent = loc.name || loc.locationId
            h.title = loc.locationId
            header.appendChild(h)
            locationsItems.appendChild(header)
            const isOpen = loc.locationId === locationId
            addPageLinks(locationsItems, "/location/" + encodeURIComponent(loc.locationId), isOpen, "dropdown-item ps-4")
            if (isOpen && loc.name) {
                locationsMenu.textContent = loc.name
            }
        })
    }
    loadLocations()
})()
