window.backend.App.GetStatus().then(s => document.getElementById("status").innerText = s);
window.backend.App.GetBytes().then(b => document.getElementById("bytes").innerText = b.toFixed(3) + " MB");
window.backend.App.GetClients().then(c => document.getElementById("clients").innerText = c);

window.runtime.EventsOn("status", s => document.getElementById("status").innerText = s);
window.runtime.EventsOn("bytes", b => document.getElementById("bytes").innerText = b.toFixed(3) + " MB");
window.runtime.EventsOn("clients", c => document.getElementById("clients").innerText = c);
window.runtime.EventsOn("peerid", id => document.getElementById("peerid").innerText = id);
window.runtime.EventsOn("connectaddr", addr => {
    document.getElementById("connectaddr").innerText = addr;
});