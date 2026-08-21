const StrengthMapping = {
    0: {
        class: 'danger',
        width: '10%',
        status: '非常弱'
    },
    1: {
        class: 'danger',
        width: '25%',
        status: '非常弱'
    },
    2: {
        class: 'warning',
        width: '50%',
        status: '弱'
    },
    3: {
        class: 'success',
        width: '75%',
        status: '良好'
    },
    4: {
        class: 'success',
        width: '100%',
        status: '非常好'
    }
}

const Progress = document.getElementById("password-strength-container")
const ProgressBar = document.getElementById("password-strength-bar")
const StrengthDescription = document.getElementById("password-strength-description")
const PasswordInput = document.getElementById("password")

const scorePassword = (candidate) => {
    let score = 0
    if (candidate.length >= 8) score += 1
    if (candidate.length >= 12) score += 1
    if (/[A-Z]/.test(candidate) && /[a-z]/.test(candidate)) score += 1
    if (/\d/.test(candidate) && /[^A-Za-z0-9]/.test(candidate)) score += 1
    return Math.min(score, 4)
}

const updatePasswordStrength = (e) => {
    const candidate = e.target.value
    if (!Progress || !ProgressBar || !StrengthDescription) {
        return
    }
    if (!candidate) {
        ProgressBar.style.width = 0
        StrengthDescription.textContent = ""
        Progress.classList.add("hidden")
        return
    }
    const evaluation = StrengthMapping[scorePassword(candidate)]
    ProgressBar.classList = `progress-bar progress-bar-${evaluation.class}`
    ProgressBar.style.width = evaluation.width
    StrengthDescription.textContent = evaluation.status
    StrengthDescription.classList = `text-${evaluation.class}`
    Progress.classList.remove("hidden")
}

if (PasswordInput) {
    PasswordInput.addEventListener("input", updatePasswordStrength)
}
