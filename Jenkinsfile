
pipeline {
    agent any

    stages {

        stage('Verify Environment') {
            steps {
                sh 'go version'
                sh 'git --version'
            }
        }

        stage('Test') {
            steps {
                echo 'Running Go unit tests...'
                sh 'go test -v ./...'
            }
        }

        stage('Build') {
            steps {
                echo 'Building Go application...'
                sh 'go build -o app .'
            }
        }
    }

    post {
        success {
            echo 'Go CI Pipeline completed successfully!'
        }

        failure {
            echo 'Go CI Pipeline failed!'
        }
    }
}
