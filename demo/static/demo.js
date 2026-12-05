// Modo demonstração. Só existe na versão estática publicada no Cloudflare
// Pages (ver demo/main.go): não há servidor nem banco, então nada pode ser
// salvo. Este arquivo carrega depois do app.js e cuida de três coisas:
//
// - o login entra direto no dashboard, com qualquer e-mail e senha
// - formulário que gravaria algo (POST) não é enviado: aparece um aviso
// - uma faixa discreta lembra que os dados são fictícios
//
// Busca e filtros (GET) continuam funcionando como links normais.
(function () {
    "use strict";

    const SAVE_NOTICE = "Demonstração: nada é salvo. No sistema de verdade, esta ação grava no banco.";
    const REPOSITORY_URL = "https://github.com/Coelho7z7/UchoaStock";

    function showNotice(text) {
        let container = document.getElementById("gs-toasts");
        if (!container) {
            container = document.createElement("div");
            container.id = "gs-toasts";
            container.className = "gs-toasts";
            document.body.appendChild(container);
        }

        const toast = document.createElement("div");
        toast.className = "gs-toast gs-toast-success";
        toast.setAttribute("role", "status");
        toast.style.setProperty("--gs-toast-duration", "4200ms");
        toast.innerHTML =
            '<span class="gs-toast-icon" aria-hidden="true"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"></circle><line x1="12" y1="16" x2="12" y2="12"></line><line x1="12" y1="8" x2="12.01" y2="8"></line></svg></span>' +
            '<span class="gs-toast-text"></span>' +
            '<button type="button" class="gs-toast-close" aria-label="Fechar">&times;</button>' +
            '<span class="gs-toast-progress" aria-hidden="true"></span>';
        toast.querySelector(".gs-toast-text").textContent = text;

        const remove = function () {
            toast.classList.remove("gs-toast-visible");
            toast.classList.add("gs-toast-leaving");
            setTimeout(function () { toast.remove(); }, 240);
        };
        toast.querySelector(".gs-toast-close").addEventListener("click", remove);
        container.appendChild(toast);
        requestAnimationFrame(function () { toast.classList.add("gs-toast-visible"); });
        setTimeout(remove, 4200);
    }

    function closeOpenModals() {
        document.querySelectorAll(".modal-create:not([hidden]), .modal-edit:not([hidden])").forEach(function (modal) {
            modal.hidden = true;
        });
    }

    function isLoginForm(form) {
        return form.getAttribute("action") === "/login";
    }

    function isLogoutForm(form) {
        return form.getAttribute("action") === "/logout";
    }

    // Decide o que fazer com um formulário que ia ser enviado. Devolve true
    // quando a demonstração tomou conta dele (e o envio deve ser barrado).
    function handleForm(form) {
        if (isLoginForm(form)) {
            window.location.href = "/dashboard";
            return true;
        }
        if (isLogoutForm(form)) {
            window.location.href = "/";
            return true;
        }
        if ((form.getAttribute("method") || "get").toLowerCase() !== "post") {
            return false;
        }
        closeOpenModals();
        showNotice(form.getAttribute("action") === "/obra-atual"
            ? "Demonstração: a obra fica fixa no Residencial Jatiúca."
            : SAVE_NOTICE);
        return true;
    }

    // Fase de captura: roda antes dos ouvintes do app.js, que conferem
    // event.defaultPrevented e então não mostram o spinner de envio.
    document.addEventListener("submit", function (event) {
        if (handleForm(event.target)) {
            event.preventDefault();
            event.stopPropagation();
        }
    }, true);

    // A confirmação de remoção do app.js envia o formulário com
    // form.submit(), que não dispara o evento submit. Por isso o submit()
    // também passa pela mesma decisão.
    const originalSubmit = HTMLFormElement.prototype.submit;
    HTMLFormElement.prototype.submit = function () {
        if (handleForm(this)) return;
        originalSubmit.call(this);
    };

    // No login os campos deixam de ser obrigatórios: "Entrar" funciona até
    // vazio, e uma linha explica isso.
    const loginForm = document.querySelector('.login-card form[action="/login"]');
    if (loginForm) {
        loginForm.querySelectorAll("[required]").forEach(function (field) {
            field.required = false;
        });
        const hint = document.createElement("p");
        hint.className = "demo-login-hint";
        hint.textContent = "Demonstração: entre com qualquer e-mail e senha, ou deixe em branco.";
        loginForm.appendChild(hint);
    }

    // Faixa da demonstração, no canto de baixo. Quem fecha não vê de novo
    // até fechar a aba (sessionStorage pode falhar em modo privado).
    let dismissed = false;
    try {
        dismissed = sessionStorage.getItem("uchoastock-demo-banner") === "fechada";
    } catch (error) {
        console.warn("Demonstração: não foi possível ler o sessionStorage.", error);
    }
    if (!dismissed) {
        const banner = document.createElement("aside");
        banner.className = "demo-banner";
        banner.setAttribute("aria-label", "Aviso da demonstração");
        banner.innerHTML =
            '<p>Versão de demonstração com dados fictícios. <a href="' + REPOSITORY_URL + '">Ver o código</a></p>' +
            '<button type="button" aria-label="Fechar aviso">&times;</button>';
        banner.querySelector("button").addEventListener("click", function () {
            banner.remove();
            try {
                sessionStorage.setItem("uchoastock-demo-banner", "fechada");
            } catch (error) {
                console.warn("Demonstração: não foi possível gravar no sessionStorage.", error);
            }
        });
        document.body.appendChild(banner);
    }
})();
