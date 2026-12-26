import UIKit

final class LoginViewController: UIViewController {
    var onAuthorized: ((String, Date, String?) -> Void)?

    private let auth = AuthGCDService()

    private let titleLabel = UILabel()
    private let subtitleLabel = UILabel()
    private let emailField = UITextField()
    private let passwordField = UITextField()
    private let loginButton = UIButton(type: .system)
    private let registerButton = UIButton(type: .system)
    private let activity = UIActivityIndicatorView(style: .medium)
    private let errorLabel = UILabel()

    override func viewDidLoad() {
        super.viewDidLoad()
        configure()
        layout()
    }

    private func configure() {
        view.backgroundColor = .systemBackground

        titleLabel.text = "Finance Analyzer"
        titleLabel.font = .systemFont(ofSize: 34, weight: .bold)
        titleLabel.textAlignment = .center

        emailField.placeholder = "Email"
        emailField.keyboardType = .emailAddress
        emailField.textContentType = .username
        emailField.autocapitalizationType = .none
        emailField.borderStyle = .roundedRect
        emailField.text = "admin@example.com"

        passwordField.placeholder = "Пароль"
        passwordField.textContentType = .password
        passwordField.isSecureTextEntry = true
        passwordField.borderStyle = .roundedRect
        passwordField.text = "admin12345"

        loginButton.setTitle("Войти", for: .normal)
        loginButton.titleLabel?.font = .systemFont(ofSize: 17, weight: .semibold)
        loginButton.configuration = .filled()
        loginButton.addTarget(self, action: #selector(loginTapped), for: .touchUpInside)

        registerButton.setTitle("Зарегистрироваться и войти", for: .normal)
        registerButton.addTarget(self, action: #selector(registerTapped), for: .touchUpInside)

        errorLabel.textColor = .systemRed
        errorLabel.numberOfLines = 0
        errorLabel.textAlignment = .center
    }

    private func layout() {
        let stack = UIStackView(arrangedSubviews: [
            titleLabel,
            subtitleLabel,
            emailField,
            passwordField,
            loginButton,
            registerButton,
            activity,
            errorLabel
        ])

        stack.axis = .vertical
        stack.spacing = 14
        stack.translatesAutoresizingMaskIntoConstraints = false

        view.addSubview(stack)

        NSLayoutConstraint.activate([
            stack.centerYAnchor.constraint(equalTo: view.centerYAnchor),
            stack.leadingAnchor.constraint(equalTo: view.leadingAnchor, constant: 28),
            stack.trailingAnchor.constraint(equalTo: view.trailingAnchor, constant: -28),

            emailField.heightAnchor.constraint(equalToConstant: 48),
            passwordField.heightAnchor.constraint(equalToConstant: 48),
            loginButton.heightAnchor.constraint(equalToConstant: 50)
        ])
    }

    @objc private func loginTapped() {
        submit(mode: .login)
    }

    @objc private func registerTapped() {
        submit(mode: .register)
    }

    private enum Mode {
        case login
        case register
    }

    private func submit(mode: Mode) {
        let email = emailField.text?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
        let password = passwordField.text ?? ""

        guard !email.isEmpty, password.count >= 8 else {
            errorLabel.text = "Введите email и пароль минимум 8 символов."
            return
        }

        setLoading(true)

        let completion: (Result<TokenPair, Error>) -> Void = { [weak self] result in
            self?.setLoading(false)

            switch result {
            case .success(let pair):
                self?.onAuthorized?(pair.accessToken, pair.expiresAt, nil)
            case .failure(let error):
                self?.errorLabel.text = error.localizedDescription
            }
        }

        switch mode {
        case .login:
            auth.login(email: email, password: password, completion: completion)
        case .register:
            auth.registerThenLogin(email: email, password: password, completion: completion)
        }
    }

    private func setLoading(_ loading: Bool) {
        loginButton.isEnabled = !loading
        registerButton.isEnabled = !loading
        emailField.isEnabled = !loading
        passwordField.isEnabled = !loading

        if loading {
            errorLabel.text = nil
            activity.startAnimating()
        } else {
            activity.stopAnimating()
        }
    }
}
