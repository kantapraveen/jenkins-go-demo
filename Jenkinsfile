
pipeline {
    agent any


    parameters {
        choice(
            name: 'DEPLOY_ENV',
            choices: ['development', 'staging', 'production'],
            description: 'Select the target environment'
        )

        booleanParam(
            name: 'PUSH_IMAGE',
            defaultValue: true,
            description: 'Push Docker image to Docker Hub?'
        )
    }


    environment {
        DOCKER_HOST = 'tcp://host.docker.internal:2375'
    }

    stages {
        stage('Identify Branch') {
            steps {
                echo "Current Branch: ${env.BRANCH_NAME}"

                script {
                    if (env.BRANCH_NAME == 'master') {
                        echo 'Running main branch pipeline'
                    } else {
                        echo 'Running feature branch pipeline'
                    }
                }
            }
        }

        stage('Verify Environment') {
            steps {
                sh 'go version'
                sh 'git --version'
            }
        }

        stage('Show Build Configuration') {
            steps {
                echo "Build Number: ${BUILD_NUMBER}"
                echo "Job Name: ${JOB_NAME}"
                echo "Deployment Environment: ${params.DEPLOY_ENV}"
                echo "Push Docker Image: ${params.PUSH_IMAGE}"
            }
        }
        
        stage('Quality Checks') {
            parallel {

                stage('Unit Tests') {
                    steps {
                        echo 'Running Go unit tests...'
                        sh 'go test -v ./...'
                    }
                }

                stage('Static Analysis') {
                    steps {
                        echo 'Running Go static analysis...'
                        sh 'go vet ./...'
                    }
                }
            }
        }


       stage('Build') {
            steps {
                echo 'Building Go application...'
                sh 'go build -o app .'
            }
            post {
                success {
                    archiveArtifacts(
                        artifacts: 'app',
                        fingerprint: true
                    )
                }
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
            when {
                allOf {
                    expression {
                        return params.PUSH_IMAGE
                    }
                    expression {
                        return env.BRANCH_NAME == 'master'
                    }
                }
            }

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
