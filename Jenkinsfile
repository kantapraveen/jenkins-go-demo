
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
                        -t kssp896/jenkins-go-demo:${BUILD_NUMBER} \
                        -t kssp896/jenkins-go-demo:latest .
                '''
            }
        }

        stage('Docker Push') {
            steps {
                withCredentials([
                    usernamePassword(
                        credentialsId: 'dockerhub-creds',
                        usernameVariable: 'DOCKER_USER',
                        passwordVariable: 'DOCKER_PASS'
                    )
                ]) {
                    sh '''
                        echo "$DOCKER_PASS" | docker login \
                            -u "$DOCKER_USER" --password-stdin

                        docker push kssp896/jenkins-go-demo:${BUILD_NUMBER}
                        docker push kssp896/jenkins-go-demo:latest

                        docker logout
                    '''
                }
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
