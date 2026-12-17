
pipeline {
    agent any

    environment {
        DOCKER_HOST = 'tcp://host.docker.internal:2375'
    }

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

        stage('Docker Build') {
            steps {
                sh '''
                    docker build \
                        -t jenkins-go-demo:${BUILD_NUMBER} \
                        -t jenkins-go-demo:latest .
                '''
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
